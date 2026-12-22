# androidjni

Zero-dependency Go runtime and NDK `c-shared` build tool for Android JNI without `gomobile` / `gobind`.

## Features

- **Single `JNI_OnLoad` with composable hooks**: packages register class/method lookups via `jni.OnLoad(func(env jni.Env) error)` from `init()` (which runs during `dlopen` before `JNI_OnLoad`).
- **Zero C files in downstream packages**: `Env` methods wrap `Call*MethodA` (`jvalue` on stack), `NewGlobalRef`/`DeleteGlobalRef`, `WithLocalFrame`, surrogate-pair-safe `UTF-8 <-> UTF-16` strings, direct `jbyteArray` copies, and `Throwable <-> Go error` mapping.
- **Goroutine-safe `WithEnv`**: automatically attaches Go OS threads via `AttachCurrentThread` and detaches them via `pthread_key_t` destructors on thread exit.
- **Generic `HandleTable[T]`**: concurrency-safe `int64` handle registry usable on all platforms (including `go test -race` on macOS/Linux).
- **`cmd/ndkbuild` CLI**: discovers `ANDROID_HOME` and the latest NDK automatically, maps ABIs (`arm64-v8a`, `armeabi-v7a`, `x86_64`, `x86`), sets `-Wl,-z,max-page-size=16384` (Android 15+ 16 KB page alignment), strips release builds, and places `.so` files into `jniLibs/<abi>/`.

## Usage

### Build `.so` libraries

```bash
go run ./cmd/ndkbuild \
  -pkg ./cmd/android/cshared \
  -name mylib \
  -out ./android/app/src/main/jniLibs \
  -abis arm64-v8a,armeabi-v7a,x86_64 \
  -api 24 \
  -release
```

### Verify CGo + `android/arm64` build

```bash
go run ./cmd/ndkbuild -verify -pkg ./cmd/android/cshared -api 24
```
