//go:build android && cgo

#include "jni_android.h"

#include <jni.h>
#include <pthread.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>

// Implemented in jni_android.go via //export.
extern int32_t androidjni_run_onload(uintptr_t env_ptr);

static JavaVM*        g_vm = NULL;
static pthread_key_t  g_detach_key;
static pthread_once_t g_key_once = PTHREAD_ONCE_INIT;

static jclass    g_runtime_exc_cls = NULL;
static jmethodID g_m_throwable_get_message = NULL;

static void detach_thread_cb(void* arg) {
    (void)arg;
    if (g_vm != NULL) {
        (*g_vm)->DetachCurrentThread(g_vm);
    }
}

static void create_detach_key(void) {
    pthread_key_create(&g_detach_key, detach_thread_cb);
}

static JNIEnv* env_from_ptr(uintptr_t env_ptr) {
    return (JNIEnv*)env_ptr;
}

uintptr_t androidjni_get_env(void) {
    if (g_vm == NULL) {
        return 0;
    }
    JNIEnv* env = NULL;
    jint rc = (*g_vm)->GetEnv(g_vm, (void**)&env, JNI_VERSION_1_6);
    if (rc == JNI_OK) {
        return (uintptr_t)env;
    }
    if (rc == JNI_EDETACHED) {
#ifdef __ANDROID__
        if ((*g_vm)->AttachCurrentThread(g_vm, &env, NULL) != JNI_OK) {
#else
        if ((*g_vm)->AttachCurrentThread(g_vm, (void**)&env, NULL) != JNI_OK) {
#endif
            return 0;
        }
        pthread_once(&g_key_once, create_detach_key);
        pthread_setspecific(g_detach_key, (void*)1);
        return (uintptr_t)env;
    }
    return 0;
}

JNIEXPORT jint JNICALL JNI_OnLoad(JavaVM* vm, void* reserved) {
    (void)reserved;
    g_vm = vm;
    pthread_once(&g_key_once, create_detach_key);

    JNIEnv* env = NULL;
    if ((*vm)->GetEnv(vm, (void**)&env, JNI_VERSION_1_6) != JNI_OK || env == NULL) {
        return JNI_ERR;
    }

    jclass exc_cls = (*env)->FindClass(env, "java/lang/RuntimeException");
    if (exc_cls == NULL) {
        return JNI_ERR;
    }
    g_runtime_exc_cls = (jclass)(*env)->NewGlobalRef(env, exc_cls);
    (*env)->DeleteLocalRef(env, exc_cls);

    jclass throwable_cls = (*env)->FindClass(env, "java/lang/Throwable");
    if (throwable_cls != NULL) {
        g_m_throwable_get_message = (*env)->GetMethodID(env, throwable_cls, "getMessage", "()Ljava/lang/String;");
        (*env)->DeleteLocalRef(env, throwable_cls);
    }

    if (g_runtime_exc_cls == NULL) {
        return JNI_ERR;
    }

    if (androidjni_run_onload((uintptr_t)env) != 0) {
        return JNI_ERR;
    }

    return JNI_VERSION_1_6;
}

// --- Standard UTF-8 <-> UTF-16 (jstring) helpers (surrogate-pair / emoji safe) ---

static char* jstring_to_utf8_internal(JNIEnv* env, jstring jstr, int32_t* out_len) {
    *out_len = 0;
    if (env == NULL || jstr == NULL) {
        return NULL;
    }
    jsize u16_len = (*env)->GetStringLength(env, jstr);
    if (u16_len <= 0) {
        return NULL;
    }
    const jchar* u16 = (*env)->GetStringChars(env, jstr, NULL);
    if (u16 == NULL) {
        return NULL;
    }

    size_t cap = (size_t)u16_len * 3 + 1;
    char* buf = (char*)malloc(cap);
    if (buf == NULL) {
        (*env)->ReleaseStringChars(env, jstr, u16);
        return NULL;
    }

    size_t pos = 0;
    for (jsize i = 0; i < u16_len; i++) {
        uint32_t cp = u16[i];
        if (cp >= 0xD800 && cp <= 0xDBFF && (i + 1) < u16_len) {
            uint32_t lo = u16[i + 1];
            if (lo >= 0xDC00 && lo <= 0xDFFF) {
                cp = 0x10000 + (((cp - 0xD800) << 10) | (lo - 0xDC00));
                i++;
            }
        }
        if (cp <= 0x7F) {
            buf[pos++] = (char)cp;
        } else if (cp <= 0x7FF) {
            buf[pos++] = (char)(0xC0 | (cp >> 6));
            buf[pos++] = (char)(0x80 | (cp & 0x3F));
        } else if (cp <= 0xFFFF) {
            buf[pos++] = (char)(0xE0 | (cp >> 12));
            buf[pos++] = (char)(0x80 | ((cp >> 6) & 0x3F));
            buf[pos++] = (char)(0x80 | (cp & 0x3F));
        } else {
            buf[pos++] = (char)(0xF0 | (cp >> 18));
            buf[pos++] = (char)(0x80 | ((cp >> 12) & 0x3F));
            buf[pos++] = (char)(0x80 | ((cp >> 6) & 0x3F));
            buf[pos++] = (char)(0x80 | (cp & 0x3F));
        }
    }
    buf[pos] = '\0';
    (*env)->ReleaseStringChars(env, jstr, u16);
    *out_len = (int32_t)pos;
    return buf;
}

static jstring utf8_to_jstring_internal(JNIEnv* env, const char* utf8, int32_t len) {
    if (env == NULL) {
        return NULL;
    }
    if (utf8 == NULL || len <= 0) {
        return (*env)->NewString(env, NULL, 0);
    }

    jchar* u16 = (jchar*)malloc((size_t)len * sizeof(jchar));
    if (u16 == NULL) {
        return (*env)->NewString(env, NULL, 0);
    }

    const uint8_t* s = (const uint8_t*)utf8;
    int32_t i = 0;
    jsize out = 0;
    while (i < len) {
        uint32_t cp = 0xFFFD;
        uint8_t b0 = s[i];
        if (b0 < 0x80) {
            cp = b0;
            i += 1;
        } else if ((b0 & 0xE0) == 0xC0 && i + 1 < len) {
            cp = ((uint32_t)(b0 & 0x1F) << 6) | (uint32_t)(s[i + 1] & 0x3F);
            i += 2;
        } else if ((b0 & 0xF0) == 0xE0 && i + 2 < len) {
            cp = ((uint32_t)(b0 & 0x0F) << 12) |
                 ((uint32_t)(s[i + 1] & 0x3F) << 6) |
                 (uint32_t)(s[i + 2] & 0x3F);
            i += 3;
        } else if ((b0 & 0xF8) == 0xF0 && i + 3 < len) {
            cp = ((uint32_t)(b0 & 0x07) << 18) |
                 ((uint32_t)(s[i + 1] & 0x3F) << 12) |
                 ((uint32_t)(s[i + 2] & 0x3F) << 6) |
                 (uint32_t)(s[i + 3] & 0x3F);
            i += 4;
        } else {
            i += 1;
        }

        if (cp <= 0xFFFF) {
            u16[out++] = (jchar)cp;
        } else if (cp <= 0x10FFFF) {
            cp -= 0x10000;
            u16[out++] = (jchar)(0xD800 + (cp >> 10));
            u16[out++] = (jchar)(0xDC00 + (cp & 0x3FF));
        } else {
            u16[out++] = (jchar)0xFFFD;
        }
    }

    jstring res = (*env)->NewString(env, u16, out);
    free(u16);
    return res;
}

static int32_t capture_exception_internal(JNIEnv* env, char** out_err, int32_t* out_err_len) {
    *out_err = NULL;
    *out_err_len = 0;
    if (env == NULL) {
        return 0;
    }
    jthrowable exc = (*env)->ExceptionOccurred(env);
    if (exc == NULL) {
        return 0;
    }
    (*env)->ExceptionClear(env);
    if (g_m_throwable_get_message != NULL) {
        jstring jmsg = (jstring)(*env)->CallObjectMethod(env, exc, g_m_throwable_get_message);
        if ((*env)->ExceptionCheck(env)) {
            (*env)->ExceptionClear(env);
        }
        if (jmsg != NULL) {
            *out_err = jstring_to_utf8_internal(env, jmsg, out_err_len);
            (*env)->DeleteLocalRef(env, jmsg);
        }
    }
    (*env)->DeleteLocalRef(env, exc);
    return -1;
}

// --- Local frames, class/method lookups, references ---

int32_t androidjni_push_local_frame(uintptr_t env_ptr, int32_t capacity) {
    JNIEnv* env = env_from_ptr(env_ptr);
    if (env == NULL) return -1;
    return (int32_t)(*env)->PushLocalFrame(env, (jint)capacity);
}

void androidjni_pop_local_frame(uintptr_t env_ptr) {
    JNIEnv* env = env_from_ptr(env_ptr);
    if (env == NULL) return;
    (*env)->PopLocalFrame(env, NULL);
}

uintptr_t androidjni_find_class(uintptr_t env_ptr, const char* name, char** out_err, int32_t* out_err_len) {
    *out_err = NULL;
    *out_err_len = 0;
    JNIEnv* env = env_from_ptr(env_ptr);
    if (env == NULL || name == NULL) return 0;
    jclass cls = (*env)->FindClass(env, name);
    if (cls == NULL) {
        capture_exception_internal(env, out_err, out_err_len);
        return 0;
    }
    return (uintptr_t)cls;
}

uintptr_t androidjni_get_method_id(uintptr_t env_ptr, uintptr_t cls_ptr, const char* name, const char* sig,
                                   int is_static, char** out_err, int32_t* out_err_len) {
    *out_err = NULL;
    *out_err_len = 0;
    JNIEnv* env = env_from_ptr(env_ptr);
    if (env == NULL || cls_ptr == 0 || name == NULL || sig == NULL) return 0;
    jmethodID mid = is_static
        ? (*env)->GetStaticMethodID(env, (jclass)cls_ptr, name, sig)
        : (*env)->GetMethodID(env, (jclass)cls_ptr, name, sig);
    if (mid == NULL) {
        capture_exception_internal(env, out_err, out_err_len);
        return 0;
    }
    return (uintptr_t)mid;
}

uintptr_t androidjni_new_global_ref(uintptr_t env_ptr, uintptr_t obj_ptr) {
    JNIEnv* env = env_from_ptr(env_ptr);
    if (env == NULL || obj_ptr == 0) return 0;
    return (uintptr_t)(*env)->NewGlobalRef(env, (jobject)obj_ptr);
}

void androidjni_delete_global_ref(uintptr_t env_ptr, uintptr_t ref_ptr) {
    JNIEnv* env = env_from_ptr(env_ptr);
    if (env == NULL || ref_ptr == 0) return;
    (*env)->DeleteGlobalRef(env, (jobject)ref_ptr);
}

void androidjni_delete_local_ref(uintptr_t env_ptr, uintptr_t obj_ptr) {
    JNIEnv* env = env_from_ptr(env_ptr);
    if (env == NULL || obj_ptr == 0) return;
    (*env)->DeleteLocalRef(env, (jobject)obj_ptr);
}

// --- Strings & byte arrays ---

char* androidjni_jstring_to_utf8(uintptr_t env_ptr, uintptr_t jstr_ptr, int32_t* out_len) {
    return jstring_to_utf8_internal(env_from_ptr(env_ptr), (jstring)jstr_ptr, out_len);
}

uintptr_t androidjni_utf8_to_jstring(uintptr_t env_ptr, const char* utf8, int32_t len) {
    return (uintptr_t)utf8_to_jstring_internal(env_from_ptr(env_ptr), utf8, len);
}

int32_t androidjni_byte_array_len(uintptr_t env_ptr, uintptr_t jarr_ptr) {
    JNIEnv* env = env_from_ptr(env_ptr);
    if (env == NULL || jarr_ptr == 0) return 0;
    return (int32_t)(*env)->GetArrayLength(env, (jbyteArray)jarr_ptr);
}

void androidjni_get_byte_array_region(uintptr_t env_ptr, uintptr_t jarr_ptr, int32_t len, uint8_t* dst) {
    JNIEnv* env = env_from_ptr(env_ptr);
    if (env == NULL || jarr_ptr == 0 || dst == NULL || len <= 0) return;
    (*env)->GetByteArrayRegion(env, (jbyteArray)jarr_ptr, 0, (jsize)len, (jbyte*)dst);
}

uintptr_t androidjni_new_byte_array(uintptr_t env_ptr, const uint8_t* src, int32_t len) {
    JNIEnv* env = env_from_ptr(env_ptr);
    if (env == NULL) return 0;
    if (len < 0) len = 0;
    jbyteArray arr = (*env)->NewByteArray(env, (jsize)len);
    if (arr != NULL && src != NULL && len > 0) {
        (*env)->SetByteArrayRegion(env, arr, 0, (jsize)len, (const jbyte*)src);
    }
    return (uintptr_t)arr;
}

// --- Exceptions ---

void androidjni_throw_runtime(uintptr_t env_ptr, const char* msg, int32_t msg_len) {
    JNIEnv* env = env_from_ptr(env_ptr);
    if (env == NULL || g_runtime_exc_cls == NULL) return;
    if (msg != NULL && msg_len > 0) {
        char* buf = (char*)malloc((size_t)msg_len + 1);
        if (buf != NULL) {
            memcpy(buf, msg, (size_t)msg_len);
            buf[msg_len] = '\0';
            (*env)->ThrowNew(env, g_runtime_exc_cls, buf);
            free(buf);
            return;
        }
    }
    (*env)->ThrowNew(env, g_runtime_exc_cls, "native error");
}

void androidjni_throw_class(uintptr_t env_ptr, const char* class_name, const char* msg, int32_t msg_len) {
    JNIEnv* env = env_from_ptr(env_ptr);
    if (env == NULL) return;
    jclass cls = (class_name != NULL) ? (*env)->FindClass(env, class_name) : NULL;
    if (cls == NULL) {
        if ((*env)->ExceptionCheck(env)) {
            (*env)->ExceptionClear(env);
        }
        androidjni_throw_runtime(env_ptr, msg, msg_len);
        return;
    }
    if (msg != NULL && msg_len > 0) {
        char* buf = (char*)malloc((size_t)msg_len + 1);
        if (buf != NULL) {
            memcpy(buf, msg, (size_t)msg_len);
            buf[msg_len] = '\0';
            (*env)->ThrowNew(env, cls, buf);
            free(buf);
            (*env)->DeleteLocalRef(env, cls);
            return;
        }
    }
    (*env)->ThrowNew(env, cls, "native error");
    (*env)->DeleteLocalRef(env, cls);
}

int32_t androidjni_capture_exception(uintptr_t env_ptr, char** out_err, int32_t* out_err_len) {
    return capture_exception_internal(env_from_ptr(env_ptr), out_err, out_err_len);
}

// --- Call*MethodA helpers (strict-aliasing-safe jvalue copy on stack) ---

static jvalue* copy_jvalues(const uint64_t* args, int32_t nargs, jvalue stack_buf[16], int* heap_alloc) {
    *heap_alloc = 0;
    if (nargs <= 0 || args == NULL) {
        return NULL;
    }
    jvalue* dst = stack_buf;
    if (nargs > 16) {
        dst = (jvalue*)malloc((size_t)nargs * sizeof(jvalue));
        if (dst == NULL) {
            return NULL;
        }
        *heap_alloc = 1;
    }
    for (int32_t i = 0; i < nargs; i++) {
        memcpy(&dst[i], &args[i], sizeof(jvalue));
    }
    return dst;
}

int32_t androidjni_call_void_a(uintptr_t env_ptr, uintptr_t target_ptr, uintptr_t mid_ptr,
                               const uint64_t* args, int32_t nargs, char** out_err, int32_t* out_err_len) {
    *out_err = NULL;
    *out_err_len = 0;
    JNIEnv* env = env_from_ptr(env_ptr);
    if (env == NULL || target_ptr == 0 || mid_ptr == 0) return 0;

    jvalue stack_buf[16];
    int heap_alloc = 0;
    jvalue* jargs = copy_jvalues(args, nargs, stack_buf, &heap_alloc);
    (*env)->CallVoidMethodA(env, (jobject)target_ptr, (jmethodID)mid_ptr, jargs);
    if (heap_alloc) free(jargs);
    return capture_exception_internal(env, out_err, out_err_len);
}

int32_t androidjni_call_bool_a(uintptr_t env_ptr, uintptr_t target_ptr, uintptr_t mid_ptr,
                               const uint64_t* args, int32_t nargs, int32_t* out_val,
                               char** out_err, int32_t* out_err_len) {
    *out_val = 0;
    *out_err = NULL;
    *out_err_len = 0;
    JNIEnv* env = env_from_ptr(env_ptr);
    if (env == NULL || target_ptr == 0 || mid_ptr == 0) return 0;

    jvalue stack_buf[16];
    int heap_alloc = 0;
    jvalue* jargs = copy_jvalues(args, nargs, stack_buf, &heap_alloc);
    jboolean res = (*env)->CallBooleanMethodA(env, (jobject)target_ptr, (jmethodID)mid_ptr, jargs);
    if (heap_alloc) free(jargs);
    if (capture_exception_internal(env, out_err, out_err_len) != 0) {
        return -1;
    }
    *out_val = (res == JNI_TRUE) ? 1 : 0;
    return 0;
}

int32_t androidjni_call_int_a(uintptr_t env_ptr, uintptr_t target_ptr, uintptr_t mid_ptr,
                              const uint64_t* args, int32_t nargs, int32_t* out_val,
                              char** out_err, int32_t* out_err_len) {
    *out_val = 0;
    *out_err = NULL;
    *out_err_len = 0;
    JNIEnv* env = env_from_ptr(env_ptr);
    if (env == NULL || target_ptr == 0 || mid_ptr == 0) return 0;

    jvalue stack_buf[16];
    int heap_alloc = 0;
    jvalue* jargs = copy_jvalues(args, nargs, stack_buf, &heap_alloc);
    jint res = (*env)->CallIntMethodA(env, (jobject)target_ptr, (jmethodID)mid_ptr, jargs);
    if (heap_alloc) free(jargs);
    if (capture_exception_internal(env, out_err, out_err_len) != 0) {
        return -1;
    }
    *out_val = (int32_t)res;
    return 0;
}

int32_t androidjni_call_long_a(uintptr_t env_ptr, uintptr_t target_ptr, uintptr_t mid_ptr,
                               const uint64_t* args, int32_t nargs, int64_t* out_val,
                               char** out_err, int32_t* out_err_len) {
    *out_val = 0;
    *out_err = NULL;
    *out_err_len = 0;
    JNIEnv* env = env_from_ptr(env_ptr);
    if (env == NULL || target_ptr == 0 || mid_ptr == 0) return 0;

    jvalue stack_buf[16];
    int heap_alloc = 0;
    jvalue* jargs = copy_jvalues(args, nargs, stack_buf, &heap_alloc);
    jlong res = (*env)->CallLongMethodA(env, (jobject)target_ptr, (jmethodID)mid_ptr, jargs);
    if (heap_alloc) free(jargs);
    if (capture_exception_internal(env, out_err, out_err_len) != 0) {
        return -1;
    }
    *out_val = (int64_t)res;
    return 0;
}

int32_t androidjni_call_object_a(uintptr_t env_ptr, uintptr_t target_ptr, uintptr_t mid_ptr,
                                 const uint64_t* args, int32_t nargs, uintptr_t* out_obj,
                                 char** out_err, int32_t* out_err_len) {
    *out_obj = 0;
    *out_err = NULL;
    *out_err_len = 0;
    JNIEnv* env = env_from_ptr(env_ptr);
    if (env == NULL || target_ptr == 0 || mid_ptr == 0) return 0;

    jvalue stack_buf[16];
    int heap_alloc = 0;
    jvalue* jargs = copy_jvalues(args, nargs, stack_buf, &heap_alloc);
    jobject res = (*env)->CallObjectMethodA(env, (jobject)target_ptr, (jmethodID)mid_ptr, jargs);
    if (heap_alloc) free(jargs);
    if (capture_exception_internal(env, out_err, out_err_len) != 0) {
        if (res != NULL) {
            (*env)->DeleteLocalRef(env, res);
        }
        return -1;
    }
    *out_obj = (uintptr_t)res;
    return 0;
}
