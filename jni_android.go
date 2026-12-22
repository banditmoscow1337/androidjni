//go:build android && cgo

package jni

/*
#include <stdlib.h>
#include "jni_android.h"
*/
import "C"

import (
	"fmt"
	"unsafe"
)

//export androidjni_run_onload
func androidjni_run_onload(envPtr C.uintptr_t) C.int32_t {
	if err := runOnLoadHooks(Env(envPtr)); err != nil {
		return -1
	}
	return 0
}

// WithEnv obtains the thread-local JNIEnv (attaching the current OS thread to
// the JavaVM if needed, with automatic detach via pthread TLS on thread exit)
// and invokes fn.
func WithEnv(fn func(env Env) error) error {
	if fn == nil {
		return nil
	}
	raw := C.androidjni_get_env()
	if raw == 0 {
		return fmt.Errorf("androidjni: failed to acquire JNIEnv")
	}
	return fn(Env(raw))
}

// WithLocalFrame wraps fn in PushLocalFrame / PopLocalFrame so all local JNI
// references created inside fn are released automatically when fn returns.
func (e Env) WithLocalFrame(capacity int32, fn func() error) error {
	if fn == nil {
		return nil
	}
	if capacity <= 0 {
		capacity = 16
	}
	if C.androidjni_push_local_frame(C.uintptr_t(e), C.int32_t(capacity)) != 0 {
		return fmt.Errorf("androidjni: PushLocalFrame(%d) failed", capacity)
	}
	defer C.androidjni_pop_local_frame(C.uintptr_t(e))
	return fn()
}

// FindClass looks up a Java/Kotlin class by its JNI slash name (for example
// "dev/nativeforms/androidkit/NativeFormsHost"). The caller owns the returned
// local Class reference and should release it with DeleteLocalRef(Object(cls)).
func (e Env) FindClass(name string) (Class, error) {
	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))

	var errBuf *C.char
	var errLen C.int32_t
	cls := C.androidjni_find_class(C.uintptr_t(e), cName, &errBuf, &errLen)
	if errBuf != nil {
		defer C.free(unsafe.Pointer(errBuf))
	}
	if cls == 0 {
		if errBuf != nil && errLen > 0 {
			return 0, &JavaError{Message: C.GoStringN(errBuf, C.int(errLen))}
		}
		return 0, fmt.Errorf("androidjni: class not found: %s", name)
	}
	return Class(cls), nil
}

// GetMethodID resolves an instance method ID on cls.
func (e Env) GetMethodID(cls Class, name, sig string) (MethodID, error) {
	return e.getMethodID(cls, name, sig, false)
}

// GetStaticMethodID resolves a static method ID on cls.
func (e Env) GetStaticMethodID(cls Class, name, sig string) (MethodID, error) {
	return e.getMethodID(cls, name, sig, true)
}

func (e Env) getMethodID(cls Class, name, sig string, isStatic bool) (MethodID, error) {
	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))
	cSig := C.CString(sig)
	defer C.free(unsafe.Pointer(cSig))

	staticFlag := C.int(0)
	if isStatic {
		staticFlag = 1
	}
	var errBuf *C.char
	var errLen C.int32_t
	mid := C.androidjni_get_method_id(C.uintptr_t(e), C.uintptr_t(cls), cName, cSig, staticFlag, &errBuf, &errLen)
	if errBuf != nil {
		defer C.free(unsafe.Pointer(errBuf))
	}
	if mid == 0 {
		if errBuf != nil && errLen > 0 {
			return 0, &JavaError{Message: C.GoStringN(errBuf, C.int(errLen))}
		}
		return 0, fmt.Errorf("androidjni: method not found: %s%s", name, sig)
	}
	return MethodID(mid), nil
}

// NewGlobalRef promotes a local object reference to a thread-safe global reference.
func (e Env) NewGlobalRef(obj Object) GlobalRef {
	if obj == 0 {
		return 0
	}
	return GlobalRef(C.androidjni_new_global_ref(C.uintptr_t(e), C.uintptr_t(obj)))
}

// DeleteGlobalRef releases a global reference previously created by NewGlobalRef.
func (e Env) DeleteGlobalRef(ref GlobalRef) {
	if ref == 0 {
		return
	}
	C.androidjni_delete_global_ref(C.uintptr_t(e), C.uintptr_t(ref))
}

// DeleteLocalRef releases a local object reference.
func (e Env) DeleteLocalRef(obj Object) {
	if obj == 0 {
		return
	}
	C.androidjni_delete_local_ref(C.uintptr_t(e), C.uintptr_t(obj))
}

// ToGoString converts a Java jstring to a Go UTF-8 string using surrogate-pair-safe
// UTF-16 decoding.
func (e Env) ToGoString(jstr Object) string {
	if jstr == 0 {
		return ""
	}
	var n C.int32_t
	buf := C.androidjni_jstring_to_utf8(C.uintptr_t(e), C.uintptr_t(jstr), &n)
	if buf == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(buf))
	if n <= 0 {
		return ""
	}
	return C.GoStringN(buf, C.int(n))
}

// NewJString creates a Java jstring from a Go UTF-8 string using surrogate-pair-safe
// UTF-16 encoding.
func (e Env) NewJString(s string) Object {
	if len(s) == 0 {
		return Object(C.androidjni_utf8_to_jstring(C.uintptr_t(e), nil, 0))
	}
	ptr := (*C.char)(unsafe.Pointer(unsafe.StringData(s)))
	return Object(C.androidjni_utf8_to_jstring(C.uintptr_t(e), ptr, C.int32_t(len(s))))
}

// ToGoBytes copies a Java jbyteArray directly into a new Go byte slice without
// intermediate C heap allocation.
func (e Env) ToGoBytes(jarr Object) []byte {
	if jarr == 0 {
		return nil
	}
	n := int(C.androidjni_byte_array_len(C.uintptr_t(e), C.uintptr_t(jarr)))
	if n <= 0 {
		return nil
	}
	out := make([]byte, n)
	C.androidjni_get_byte_array_region(
		C.uintptr_t(e),
		C.uintptr_t(jarr),
		C.int32_t(n),
		(*C.uint8_t)(unsafe.Pointer(&out[0])),
	)
	return out
}

// NewByteArray creates a Java jbyteArray initialized with a copy of b.
func (e Env) NewByteArray(b []byte) Object {
	if len(b) == 0 {
		return Object(C.androidjni_new_byte_array(C.uintptr_t(e), nil, 0))
	}
	ptr := (*C.uint8_t)(unsafe.Pointer(&b[0]))
	return Object(C.androidjni_new_byte_array(C.uintptr_t(e), ptr, C.int32_t(len(b))))
}

// ThrowRuntime schedules a java.lang.RuntimeException with err.Error() to be
// thrown when control returns to Kotlin/Java.
func (e Env) ThrowRuntime(err error) {
	if err == nil {
		return
	}
	msg := err.Error()
	var ptr *C.char
	if len(msg) > 0 {
		ptr = (*C.char)(unsafe.Pointer(unsafe.StringData(msg)))
	}
	C.androidjni_throw_runtime(C.uintptr_t(e), ptr, C.int32_t(len(msg)))
}

// Throw schedules a Java exception of className (JNI slash format) with msg.
func (e Env) Throw(className, msg string) {
	cClass := C.CString(className)
	defer C.free(unsafe.Pointer(cClass))
	var ptr *C.char
	if len(msg) > 0 {
		ptr = (*C.char)(unsafe.Pointer(unsafe.StringData(msg)))
	}
	C.androidjni_throw_class(C.uintptr_t(e), cClass, ptr, C.int32_t(len(msg)))
}

// CaptureException checks for a pending JVM exception, clears it, and returns
// a *JavaError if one was pending.
func (e Env) CaptureException() error {
	var errBuf *C.char
	var errLen C.int32_t
	rc := C.androidjni_capture_exception(C.uintptr_t(e), &errBuf, &errLen)
	if errBuf != nil {
		defer C.free(unsafe.Pointer(errBuf))
	}
	if rc != 0 {
		return javaErrorFromBuf(errBuf, errLen)
	}
	return nil
}

func argsPtr(args []Value) (*C.uint64_t, C.int32_t) {
	if len(args) == 0 {
		return nil, 0
	}
	return (*C.uint64_t)(unsafe.Pointer(&args[0])), C.int32_t(len(args))
}

func javaErrorFromBuf(buf *C.char, length C.int32_t) error {
	if buf != nil && length > 0 {
		return &JavaError{Message: C.GoStringN(buf, C.int(length))}
	}
	return &JavaError{}
}

// CallVoid invokes a void instance method on target and returns any Java
// exception as *JavaError.
func (e Env) CallVoid(target GlobalRef, mid MethodID, args ...Value) error {
	ptr, n := argsPtr(args)
	var errBuf *C.char
	var errLen C.int32_t
	rc := C.androidjni_call_void_a(C.uintptr_t(e), C.uintptr_t(target), C.uintptr_t(mid), ptr, n, &errBuf, &errLen)
	if errBuf != nil {
		defer C.free(unsafe.Pointer(errBuf))
	}
	if rc != 0 {
		return javaErrorFromBuf(errBuf, errLen)
	}
	return nil
}

// CallBool invokes a boolean instance method on target.
func (e Env) CallBool(target GlobalRef, mid MethodID, args ...Value) (bool, error) {
	ptr, n := argsPtr(args)
	var out C.int32_t
	var errBuf *C.char
	var errLen C.int32_t
	rc := C.androidjni_call_bool_a(C.uintptr_t(e), C.uintptr_t(target), C.uintptr_t(mid), ptr, n, &out, &errBuf, &errLen)
	if errBuf != nil {
		defer C.free(unsafe.Pointer(errBuf))
	}
	if rc != 0 {
		return false, javaErrorFromBuf(errBuf, errLen)
	}
	return out != 0, nil
}

// CallInt invokes an int instance method on target.
func (e Env) CallInt(target GlobalRef, mid MethodID, args ...Value) (int32, error) {
	ptr, n := argsPtr(args)
	var out C.int32_t
	var errBuf *C.char
	var errLen C.int32_t
	rc := C.androidjni_call_int_a(C.uintptr_t(e), C.uintptr_t(target), C.uintptr_t(mid), ptr, n, &out, &errBuf, &errLen)
	if errBuf != nil {
		defer C.free(unsafe.Pointer(errBuf))
	}
	if rc != 0 {
		return 0, javaErrorFromBuf(errBuf, errLen)
	}
	return int32(out), nil
}

// CallLong invokes a long instance method on target.
func (e Env) CallLong(target GlobalRef, mid MethodID, args ...Value) (int64, error) {
	ptr, n := argsPtr(args)
	var out C.int64_t
	var errBuf *C.char
	var errLen C.int32_t
	rc := C.androidjni_call_long_a(C.uintptr_t(e), C.uintptr_t(target), C.uintptr_t(mid), ptr, n, &out, &errBuf, &errLen)
	if errBuf != nil {
		defer C.free(unsafe.Pointer(errBuf))
	}
	if rc != 0 {
		return 0, javaErrorFromBuf(errBuf, errLen)
	}
	return int64(out), nil
}

// CallObject invokes an Object-returning instance method on target. The caller
// owns the returned local Object reference and should release it with DeleteLocalRef.
func (e Env) CallObject(target GlobalRef, mid MethodID, args ...Value) (Object, error) {
	ptr, n := argsPtr(args)
	var out C.uintptr_t
	var errBuf *C.char
	var errLen C.int32_t
	rc := C.androidjni_call_object_a(C.uintptr_t(e), C.uintptr_t(target), C.uintptr_t(mid), ptr, n, &out, &errBuf, &errLen)
	if errBuf != nil {
		defer C.free(unsafe.Pointer(errBuf))
	}
	if rc != 0 {
		return 0, javaErrorFromBuf(errBuf, errLen)
	}
	return Object(out), nil
}

// CallString invokes a String-returning instance method on target, converts the
// result to a Go UTF-8 string, and releases the temporary local jstring reference.
func (e Env) CallString(target GlobalRef, mid MethodID, args ...Value) (string, error) {
	obj, err := e.CallObject(target, mid, args...)
	if err != nil {
		return "", err
	}
	if obj == 0 {
		return "", nil
	}
	defer e.DeleteLocalRef(obj)
	return e.ToGoString(obj), nil
}

// CallBytes invokes a byte[]-returning instance method on target, copies the
// bytes into a Go slice, and releases the temporary local jbyteArray reference.
func (e Env) CallBytes(target GlobalRef, mid MethodID, args ...Value) ([]byte, error) {
	obj, err := e.CallObject(target, mid, args...)
	if err != nil {
		return nil, err
	}
	if obj == 0 {
		return nil, nil
	}
	defer e.DeleteLocalRef(obj)
	return e.ToGoBytes(obj), nil
}
