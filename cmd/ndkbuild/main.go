// Command ndkbuild compiles a Go package main into Android NDK c-shared (.so)
// libraries (without gomobile) and places them under jniLibs/<abi>/lib<name>.so.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

type abiSpec struct {
	ABI         string
	GOARCH      string
	GOARM       string
	ClangPrefix string
}

var supportedABIs = map[string]abiSpec{
	"arm64-v8a":   {ABI: "arm64-v8a", GOARCH: "arm64", ClangPrefix: "aarch64-linux-android"},
	"armeabi-v7a": {ABI: "armeabi-v7a", GOARCH: "arm", GOARM: "7", ClangPrefix: "armv7a-linux-androideabi"},
	"x86_64":      {ABI: "x86_64", GOARCH: "amd64", ClangPrefix: "x86_64-linux-android"},
	"x86":         {ABI: "x86", GOARCH: "386", ClangPrefix: "i686-linux-android"},
}

type config struct {
	Pkg     string
	Name    string
	OutDir  string
	ABIs    []string
	API     int
	Release bool
	Page16K bool
	Verify  bool
	Tags    string
	SDKDir  string
	NDKDir  string
	DryRun  bool
	GoBin   string
}

func main() {
	var abisFlag string
	var cfg config

	flag.StringVar(&cfg.Pkg, "pkg", "", "Go main package to build with -buildmode=c-shared (required)")
	flag.StringVar(&cfg.Name, "name", "", "Library base name: \"foo\" -> libfoo.so (required unless -verify)")
	flag.StringVar(&cfg.OutDir, "out", "", "Output jniLibs directory (required unless -verify)")
	flag.StringVar(&abisFlag, "abis", "arm64-v8a", "Comma- or space-separated Android ABIs (arm64-v8a,armeabi-v7a,x86_64,x86)")
	flag.IntVar(&cfg.API, "api", 24, "Android API level for NDK clang target")
	flag.BoolVar(&cfg.Release, "release", false, "Build stripped release .so (-trimpath -ldflags=\"-s -w\")")
	flag.BoolVar(&cfg.Page16K, "page16k", true, "Pass -Wl,-z,max-page-size=16384 for Android 15+ 16 KB page alignment")
	flag.BoolVar(&cfg.Verify, "verify", false, "Run go vet and compile a temporary arm64-v8a c-shared .so to verify")
	flag.StringVar(&cfg.Tags, "tags", "", "Additional Go build tags")
	flag.StringVar(&cfg.SDKDir, "sdk", "", "Android SDK directory (default: ANDROID_HOME / ANDROID_SDK_ROOT / ~/Library/Android/sdk)")
	flag.StringVar(&cfg.NDKDir, "ndk", "", "Android NDK directory (default: ANDROID_NDK_HOME or latest under <sdk>/ndk)")
	flag.BoolVar(&cfg.DryRun, "dry-run", false, "Print commands without executing them")
	flag.StringVar(&cfg.GoBin, "go", "go", "Path to Go binary")
	flag.Parse()

	cfg.ABIs = splitABIs(abisFlag)

	if err := run(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "ndkbuild: %v\n", err)
		os.Exit(1)
	}
}

func run(cfg config) error {
	if cfg.Pkg == "" {
		return fmt.Errorf("-pkg is required")
	}
	if !cfg.Verify {
		if cfg.Name == "" {
			return fmt.Errorf("-name is required")
		}
		if cfg.OutDir == "" {
			return fmt.Errorf("-out is required")
		}
	}
	if cfg.API < 21 {
		return fmt.Errorf("-api must be >= 21, got %d", cfg.API)
	}

	sdkDir := resolveSDK(cfg.SDKDir)
	ndkDir, err := resolveNDK(cfg.NDKDir, sdkDir)
	if err != nil {
		return err
	}
	llvmBin, err := resolveLLVMBin(ndkDir, runtime.GOOS)
	if err != nil {
		return err
	}

	if cfg.Verify {
		return runVerify(cfg, llvmBin)
	}

	if len(cfg.ABIs) == 0 {
		return fmt.Errorf("no Android ABIs specified")
	}
	soName := normalizeSOName(cfg.Name)

	for _, abiName := range cfg.ABIs {
		spec, ok := supportedABIs[abiName]
		if !ok {
			return fmt.Errorf("unsupported ABI %q (expected arm64-v8a, armeabi-v7a, x86_64, or x86)", abiName)
		}
		cc := filepath.Join(llvmBin, fmt.Sprintf("%s%d-clang", spec.ClangPrefix, cfg.API))
		if !cfg.DryRun {
			if st, err := os.Stat(cc); err != nil || st.IsDir() {
				return fmt.Errorf("NDK compiler not found: %s", cc)
			}
		}

		abiOutDir := filepath.Join(cfg.OutDir, spec.ABI)
		soPath := filepath.Join(abiOutDir, soName)
		if !cfg.DryRun {
			if err := os.MkdirAll(abiOutDir, 0o755); err != nil {
				return fmt.Errorf("mkdir %s: %w", abiOutDir, err)
			}
		}

		args := buildGoArgs(cfg, soPath)
		env := buildEnv(os.Environ(), spec, cc, cfg.Page16K)

		mode := "debug"
		if cfg.Release {
			mode = "release"
		}
		fmt.Printf("==> Building %s %s for %s (GOARCH=%s, API %d)...\n", mode, soName, spec.ABI, spec.GOARCH, cfg.API)
		if err := execCmd(cfg.DryRun, cfg.GoBin, args, env); err != nil {
			return fmt.Errorf("build %s (%s): %w", soName, spec.ABI, err)
		}
		if !cfg.DryRun {
			// Remove unused c-shared header generated alongside the .so.
			_ = os.Remove(strings.TrimSuffix(soPath, ".so") + ".h")
			if fi, err := os.Stat(soPath); err == nil {
				fmt.Printf("    %s (%.2f MB)\n", soPath, float64(fi.Size())/(1024*1024))
			}
		}
	}
	return nil
}

func runVerify(cfg config, llvmBin string) error {
	spec := supportedABIs["arm64-v8a"]
	cc := filepath.Join(llvmBin, fmt.Sprintf("%s%d-clang", spec.ClangPrefix, cfg.API))
	if !cfg.DryRun {
		if st, err := os.Stat(cc); err != nil || st.IsDir() {
			return fmt.Errorf("NDK compiler not found: %s", cc)
		}
	}

	env := buildEnv(os.Environ(), spec, cc, cfg.Page16K)
	vetArgs := []string{"vet"}
	if cfg.Tags != "" {
		vetArgs = append(vetArgs, "-tags", cfg.Tags)
	}
	vetArgs = append(vetArgs, cfg.Pkg)

	fmt.Printf("==> Verifying android/arm64 CGo vet (%s)...\n", cfg.Pkg)
	if err := execCmd(cfg.DryRun, cfg.GoBin, vetArgs, env); err != nil {
		return fmt.Errorf("go vet: %w", err)
	}

	tmpDir, err := os.MkdirTemp("", "ndkbuild-verify-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	tmpSO := filepath.Join(tmpDir, "libverify.so")
	buildArgs := buildGoArgs(cfg, tmpSO)
	fmt.Printf("==> Verifying android/arm64 c-shared build (%s)...\n", cfg.Pkg)
	if err := execCmd(cfg.DryRun, cfg.GoBin, buildArgs, env); err != nil {
		return fmt.Errorf("go build -buildmode=c-shared: %w", err)
	}
	fmt.Println("OK: android/arm64 CGo vet & c-shared build succeeded")
	return nil
}

func splitABIs(raw string) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t'
	})
	seen := make(map[string]struct{}, len(fields))
	var out []string
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		if _, dup := seen[f]; dup {
			continue
		}
		seen[f] = struct{}{}
		out = append(out, f)
	}
	return out
}

func normalizeSOName(name string) string {
	n := strings.TrimSpace(name)
	if !strings.HasPrefix(n, "lib") {
		n = "lib" + n
	}
	if !strings.HasSuffix(n, ".so") {
		n += ".so"
	}
	return n
}

func buildGoArgs(cfg config, outPath string) []string {
	args := []string{"build", "-buildmode=c-shared"}
	if cfg.Tags != "" {
		args = append(args, "-tags", cfg.Tags)
	}
	if cfg.Release {
		args = append(args, "-trimpath", "-ldflags=-s -w")
	}
	args = append(args, "-o", outPath, cfg.Pkg)
	return args
}

func buildEnv(base []string, spec abiSpec, cc string, page16K bool) []string {
	overrides := map[string]string{
		"GOOS":        "android",
		"GOARCH":      spec.GOARCH,
		"GOARM":       spec.GOARM,
		"CGO_ENABLED": "1",
		"CC":          cc,
	}
	var existingLDFLAGS string
	out := make([]string, 0, len(base)+len(overrides)+1)
	for _, kv := range base {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		if k == "CGO_LDFLAGS" {
			existingLDFLAGS = v
			continue
		}
		if _, replaced := overrides[k]; replaced {
			continue
		}
		out = append(out, kv)
	}
	for k, v := range overrides {
		out = append(out, k+"="+v)
	}
	if page16K {
		const flag16K = "-Wl,-z,max-page-size=16384"
		if !strings.Contains(existingLDFLAGS, "max-page-size") {
			if existingLDFLAGS == "" {
				existingLDFLAGS = flag16K
			} else {
				existingLDFLAGS = existingLDFLAGS + " " + flag16K
			}
		}
	}
	if existingLDFLAGS != "" {
		out = append(out, "CGO_LDFLAGS="+existingLDFLAGS)
	}
	return out
}

func resolveSDK(explicit string) string {
	if explicit != "" {
		return explicit
	}
	if v := os.Getenv("ANDROID_HOME"); v != "" {
		return v
	}
	if v := os.Getenv("ANDROID_SDK_ROOT"); v != "" {
		return v
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if runtime.GOOS == "darwin" {
			return filepath.Join(home, "Library", "Android", "sdk")
		}
		return filepath.Join(home, "Android", "Sdk")
	}
	return ""
}

func resolveNDK(explicit, sdkDir string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}
	if v := os.Getenv("ANDROID_NDK_HOME"); v != "" {
		return v, nil
	}
	if sdkDir == "" {
		return "", fmt.Errorf("Android SDK not found (set ANDROID_HOME or -ndk)")
	}
	ndkParent := filepath.Join(sdkDir, "ndk")
	entries, err := os.ReadDir(ndkParent)
	if err != nil {
		return "", fmt.Errorf("Android NDK not found under %s (set ANDROID_NDK_HOME or -ndk): %w", ndkParent, err)
	}
	var versions []string
	for _, e := range entries {
		if e.IsDir() {
			versions = append(versions, e.Name())
		}
	}
	if len(versions) == 0 {
		return "", fmt.Errorf("no NDK versions found under %s", ndkParent)
	}
	sort.Slice(versions, func(i, j int) bool {
		return compareVersionStrings(versions[i], versions[j]) < 0
	})
	return filepath.Join(ndkParent, versions[len(versions)-1]), nil
}

func resolveLLVMBin(ndkDir, goos string) (string, error) {
	hostTag := "linux-x86_64"
	if goos == "darwin" {
		hostTag = "darwin-x86_64"
	}
	bin := filepath.Join(ndkDir, "toolchains", "llvm", "prebuilt", hostTag, "bin")
	if st, err := os.Stat(bin); err != nil || !st.IsDir() {
		return "", fmt.Errorf("NDK LLVM toolchain not found at %s", bin)
	}
	return bin, nil
}

func compareVersionStrings(a, b string) int {
	pa := strings.Split(a, ".")
	pb := strings.Split(b, ".")
	n := len(pa)
	if len(pb) > n {
		n = len(pb)
	}
	for i := 0; i < n; i++ {
		var sa, sb string
		if i < len(pa) {
			sa = pa[i]
		}
		if i < len(pb) {
			sb = pb[i]
		}
		na, erra := strconv.Atoi(sa)
		nb, errb := strconv.Atoi(sb)
		if erra == nil && errb == nil {
			if na != nb {
				if na < nb {
					return -1
				}
				return 1
			}
			continue
		}
		if sa != sb {
			if sa < sb {
				return -1
			}
			return 1
		}
	}
	return 0
}

func execCmd(dryRun bool, bin string, args, env []string) error {
	if dryRun {
		fmt.Printf("[dry-run] %s %s\n", bin, strings.Join(args, " "))
		return nil
	}
	cmd := exec.Command(bin, args...)
	cmd.Env = env
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
