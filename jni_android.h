#ifndef ANDROIDJNI_H
#define ANDROIDJNI_H

#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

uintptr_t androidjni_get_env(void);

int32_t   androidjni_push_local_frame(uintptr_t env_ptr, int32_t capacity);
void      androidjni_pop_local_frame(uintptr_t env_ptr);

uintptr_t androidjni_find_class(uintptr_t env_ptr, const char* name, char** out_err, int32_t* out_err_len);
uintptr_t androidjni_get_method_id(uintptr_t env_ptr, uintptr_t cls_ptr, const char* name, const char* sig, int is_static, char** out_err, int32_t* out_err_len);

uintptr_t androidjni_new_global_ref(uintptr_t env_ptr, uintptr_t obj_ptr);
void      androidjni_delete_global_ref(uintptr_t env_ptr, uintptr_t ref_ptr);
void      androidjni_delete_local_ref(uintptr_t env_ptr, uintptr_t obj_ptr);

char*     androidjni_jstring_to_utf8(uintptr_t env_ptr, uintptr_t jstr_ptr, int32_t* out_len);
uintptr_t androidjni_utf8_to_jstring(uintptr_t env_ptr, const char* utf8, int32_t len);

int32_t   androidjni_byte_array_len(uintptr_t env_ptr, uintptr_t jarr_ptr);
void      androidjni_get_byte_array_region(uintptr_t env_ptr, uintptr_t jarr_ptr, int32_t len, uint8_t* dst);
uintptr_t androidjni_new_byte_array(uintptr_t env_ptr, const uint8_t* src, int32_t len);

void      androidjni_throw_runtime(uintptr_t env_ptr, const char* msg, int32_t msg_len);
void      androidjni_throw_class(uintptr_t env_ptr, const char* class_name, const char* msg, int32_t msg_len);
int32_t   androidjni_capture_exception(uintptr_t env_ptr, char** out_err, int32_t* out_err_len);

int32_t   androidjni_call_void_a(uintptr_t env_ptr, uintptr_t target_ptr, uintptr_t mid_ptr, const uint64_t* args, int32_t nargs, char** out_err, int32_t* out_err_len);
int32_t   androidjni_call_bool_a(uintptr_t env_ptr, uintptr_t target_ptr, uintptr_t mid_ptr, const uint64_t* args, int32_t nargs, int32_t* out_val, char** out_err, int32_t* out_err_len);
int32_t   androidjni_call_int_a(uintptr_t env_ptr, uintptr_t target_ptr, uintptr_t mid_ptr, const uint64_t* args, int32_t nargs, int32_t* out_val, char** out_err, int32_t* out_err_len);
int32_t   androidjni_call_long_a(uintptr_t env_ptr, uintptr_t target_ptr, uintptr_t mid_ptr, const uint64_t* args, int32_t nargs, int64_t* out_val, char** out_err, int32_t* out_err_len);
int32_t   androidjni_call_object_a(uintptr_t env_ptr, uintptr_t target_ptr, uintptr_t mid_ptr, const uint64_t* args, int32_t nargs, uintptr_t* out_obj, char** out_err, int32_t* out_err_len);

#ifdef __cplusplus
}
#endif

#endif // ANDROIDJNI_H
