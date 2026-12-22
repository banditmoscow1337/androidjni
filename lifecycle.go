package jni

import "sync"

var (
	onLoadMu    sync.Mutex
	onLoadHooks []func(env Env) error
)

// OnLoad registers a hook that runs inside JNI_OnLoad when the shared library
// is loaded by Android's System.loadLibrary. Call OnLoad from package init()
// functions to resolve and cache class/method IDs. If any hook returns a
// non-nil error, JNI_OnLoad fails and returns JNI_ERR.
func OnLoad(fn func(env Env) error) {
	if fn == nil {
		return
	}
	onLoadMu.Lock()
	onLoadHooks = append(onLoadHooks, fn)
	onLoadMu.Unlock()
}

func runOnLoadHooks(env Env) error {
	onLoadMu.Lock()
	hooks := make([]func(env Env) error, len(onLoadHooks))
	copy(hooks, onLoadHooks)
	onLoadMu.Unlock()

	for _, fn := range hooks {
		if err := fn(env); err != nil {
			return err
		}
	}
	return nil
}

// LookupMethods resolves all methods listed in specs on className (JNI slash
// format, e.g. "dev/nativeforms/androidkit/NativeFormsHost") and releases the
// local class reference before returning.
func (e Env) LookupMethods(className string, specs ...MethodSpec) error {
	cls, err := e.FindClass(className)
	if err != nil {
		return err
	}
	defer e.DeleteLocalRef(Object(cls))

	for _, s := range specs {
		if s.Dst == nil {
			continue
		}
		var mid MethodID
		if s.Static {
			mid, err = e.GetStaticMethodID(cls, s.Name, s.Sig)
		} else {
			mid, err = e.GetMethodID(cls, s.Name, s.Sig)
		}
		if err != nil {
			return err
		}
		*s.Dst = mid
	}
	return nil
}
