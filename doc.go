// Package jni provides a zero-dependency Android JNI runtime and NDK c-shared
// bridge for Go applications built with -buildmode=c-shared (without gomobile).
//
// It owns the single JNI_OnLoad entry point for the shared library, manages
// JavaVM thread attachment/detachment via pthread TLS destructors, provides
// surrogate-pair-safe UTF-8 <-> UTF-16 string conversion, maps JNI exceptions
// to Go errors, and supplies a generic HandleTable for managing Go objects
// referenced from Kotlin/Java.
//
// Downstream packages register their JNI class/method lookup hooks in init()
// via [OnLoad] and write //export Java_... functions directly in Go without
// duplicating C glue files.
package jni
