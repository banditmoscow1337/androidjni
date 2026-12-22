package jni

import (
	"errors"
	"math"
)

// ErrNotAndroid is returned by JNI runtime functions when called outside an
// android/cgo build.
var ErrNotAndroid = errors.New("androidjni: unavailable outside android/cgo")

// Env is an opaque handle to a thread-local JNIEnv*.
// It is valid only on the OS thread that obtained it and must not be cached
// across goroutines.
type Env uintptr

// Object is an opaque handle to a JNI local reference (jobject, jstring,
// jbyteArray, etc.). Local references are valid only until the current native
// call or local frame returns.
type Object uintptr

// GlobalRef is an opaque handle to a JNI global reference (jobject) created
// via [Env.NewGlobalRef]. It remains valid across threads until released with
// [Env.DeleteGlobalRef].
type GlobalRef uintptr

// Class is an opaque handle to a JNI jclass reference.
type Class uintptr

// MethodID is an opaque handle to a cached JNI jmethodID. Method IDs remain
// valid for the lifetime of the JVM once looked up.
type MethodID uintptr

// Value encodes a single 64-bit JNI jvalue argument for Call*MethodA calls.
// All Android ABIs (arm64-v8a, armeabi-v7a, x86_64, x86) are little-endian and
// store every jvalue union member starting at offset 0 of an 8-byte slot.
type Value uint64

// Bool encodes a jboolean JNI argument.
func Bool(v bool) Value {
	if v {
		return 1
	}
	return 0
}

// Byte encodes a jbyte JNI argument.
func Byte(v int8) Value { return Value(uint8(v)) }

// Char encodes a jchar (UTF-16 code unit) JNI argument.
func Char(v uint16) Value { return Value(v) }

// Short encodes a jshort JNI argument.
func Short(v int16) Value { return Value(uint16(v)) }

// Int encodes a jint JNI argument.
func Int(v int32) Value { return Value(uint32(v)) }

// Long encodes a jlong JNI argument.
func Long(v int64) Value { return Value(uint64(v)) }

// Float encodes a jfloat JNI argument.
func Float(v float32) Value { return Value(math.Float32bits(v)) }

// Double encodes a jdouble JNI argument.
func Double(v float64) Value { return Value(math.Float64bits(v)) }

// Obj encodes a local jobject JNI argument.
func Obj(v Object) Value { return Value(v) }

// Ref encodes a global jobject JNI argument.
func Ref(v GlobalRef) Value { return Value(v) }

// MethodSpec describes a single Java/Kotlin method to resolve in [Env.LookupMethods].
type MethodSpec struct {
	Name   string
	Sig    string
	Static bool
	Dst    *MethodID
}

// JavaError represents a Java/Kotlin Throwable caught during a JNI call.
type JavaError struct {
	Message string
}

// Error implements the error interface.
func (e *JavaError) Error() string {
	if e == nil || e.Message == "" {
		return "androidjni: java exception"
	}
	return e.Message
}
