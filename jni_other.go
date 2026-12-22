//go:build !android || !cgo

package jni

// WithEnv returns ErrNotAndroid outside android/cgo builds.
func WithEnv(fn func(env Env) error) error {
	return ErrNotAndroid
}

// WithLocalFrame returns ErrNotAndroid outside android/cgo builds.
func (e Env) WithLocalFrame(capacity int32, fn func() error) error {
	return ErrNotAndroid
}

// FindClass returns ErrNotAndroid outside android/cgo builds.
func (e Env) FindClass(name string) (Class, error) { return 0, ErrNotAndroid }

// GetMethodID returns ErrNotAndroid outside android/cgo builds.
func (e Env) GetMethodID(cls Class, name, sig string) (MethodID, error) { return 0, ErrNotAndroid }

// GetStaticMethodID returns ErrNotAndroid outside android/cgo builds.
func (e Env) GetStaticMethodID(cls Class, name, sig string) (MethodID, error) {
	return 0, ErrNotAndroid
}

// NewGlobalRef is a no-op outside android/cgo builds.
func (e Env) NewGlobalRef(obj Object) GlobalRef { return 0 }

// DeleteGlobalRef is a no-op outside android/cgo builds.
func (e Env) DeleteGlobalRef(ref GlobalRef) {}

// DeleteLocalRef is a no-op outside android/cgo builds.
func (e Env) DeleteLocalRef(obj Object) {}

// ToGoString returns "" outside android/cgo builds.
func (e Env) ToGoString(jstr Object) string { return "" }

// NewJString returns 0 outside android/cgo builds.
func (e Env) NewJString(s string) Object { return 0 }

// ToGoBytes returns nil outside android/cgo builds.
func (e Env) ToGoBytes(jarr Object) []byte { return nil }

// NewByteArray returns 0 outside android/cgo builds.
func (e Env) NewByteArray(b []byte) Object { return 0 }

// ThrowRuntime is a no-op outside android/cgo builds.
func (e Env) ThrowRuntime(err error) {}

// Throw is a no-op outside android/cgo builds.
func (e Env) Throw(className, msg string) {}

// CaptureException returns nil outside android/cgo builds.
func (e Env) CaptureException() error { return nil }

// CallVoid returns ErrNotAndroid outside android/cgo builds.
func (e Env) CallVoid(target GlobalRef, mid MethodID, args ...Value) error { return ErrNotAndroid }

// CallBool returns ErrNotAndroid outside android/cgo builds.
func (e Env) CallBool(target GlobalRef, mid MethodID, args ...Value) (bool, error) {
	return false, ErrNotAndroid
}

// CallInt returns ErrNotAndroid outside android/cgo builds.
func (e Env) CallInt(target GlobalRef, mid MethodID, args ...Value) (int32, error) {
	return 0, ErrNotAndroid
}

// CallLong returns ErrNotAndroid outside android/cgo builds.
func (e Env) CallLong(target GlobalRef, mid MethodID, args ...Value) (int64, error) {
	return 0, ErrNotAndroid
}

// CallObject returns ErrNotAndroid outside android/cgo builds.
func (e Env) CallObject(target GlobalRef, mid MethodID, args ...Value) (Object, error) {
	return 0, ErrNotAndroid
}

// CallString returns ErrNotAndroid outside android/cgo builds.
func (e Env) CallString(target GlobalRef, mid MethodID, args ...Value) (string, error) {
	return "", ErrNotAndroid
}

// CallBytes returns ErrNotAndroid outside android/cgo builds.
func (e Env) CallBytes(target GlobalRef, mid MethodID, args ...Value) ([]byte, error) {
	return nil, ErrNotAndroid
}
