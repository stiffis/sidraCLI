#include <node_api.h>
#include <stdlib.h>
#include <string.h>
#include "libsidra.h"

// The Go worker owns dispatch until SidraRun returns. Completion releases it
// on the JS thread after the worker and all synchronous dispatches have exited.
static napi_threadsafe_function dispatch;
static napi_async_work worker;
static napi_deferred finished;
static int exit_code;
static int started;
static uintptr_t bridge;

int sidra_dispatch(const void *data, size_t size) {
    // A multi-selection can contain thousands of library tracks.
    if (!size || size > 1048576) return 0;
    char *message = malloc(size + 1);
    if (!message) return 0;
    memcpy(message, data, size);
    message[size] = '\0';
    if (napi_call_threadsafe_function(dispatch, message, napi_tsfn_nonblocking) != napi_ok) {
        free(message);
        return 0;
    }
    return 1;
}

static void call_js(napi_env env, napi_value callback, void *context, void *data) {
    if (env && callback) {
        napi_value receiver, message;
        napi_get_undefined(env, &receiver);
        if (napi_create_string_utf8(env, data, NAPI_AUTO_LENGTH, &message) == napi_ok)
            napi_call_function(env, receiver, callback, 1, &message, NULL);
    }
    free(data);
}

static void run_tui(napi_env env, void *data) { exit_code = SidraRun(bridge); }

static void complete(napi_env env, napi_status status, void *data) {
    napi_value code;
    SidraFree(bridge);
    bridge = 0;
    napi_release_threadsafe_function(dispatch, napi_tsfn_release);
    napi_create_int32(env, status == napi_ok ? exit_code : 1, &code);
    napi_resolve_deferred(env, finished, code);
    napi_delete_async_work(env, worker);
}

static napi_value start(napi_env env, napi_callback_info info) {
    napi_value cb, name, promise;
    size_t argc = 1;
    napi_valuetype type;
    napi_get_cb_info(env, info, &argc, &cb, NULL, NULL);
    if (started || argc != 1 || napi_typeof(env, cb, &type) != napi_ok || type != napi_function) {
        napi_throw_error(env, NULL, "start requires one callback and runs once");
        return NULL;
    }
    napi_create_string_utf8(env, "sidraCLI", NAPI_AUTO_LENGTH, &name);
    if (napi_create_threadsafe_function(env, cb, NULL, name, 64, 1, NULL, NULL, NULL, call_js, &dispatch) != napi_ok) goto fail;
    if (napi_create_promise(env, &finished, &promise) != napi_ok ||
        napi_create_async_work(env, NULL, name, run_tui, complete, NULL, &worker) != napi_ok) goto release;
    bridge = SidraNew();
    if (napi_queue_async_work(env, worker) != napi_ok) {
        SidraFree(bridge);
        bridge = 0;
        napi_delete_async_work(env, worker);
        goto release;
    }
    started = 1;
    return promise;
release:
    napi_release_threadsafe_function(dispatch, napi_tsfn_abort);
fail:
    napi_throw_error(env, NULL, "could not start the native TUI");
    return NULL;
}

static napi_value reply(napi_env env, napi_callback_info info) {
    napi_value arg;
    size_t argc = 1, length;
    napi_get_cb_info(env, info, &argc, &arg, NULL, NULL);
    if (argc != 1 || napi_get_value_string_utf8(env, arg, NULL, 0, &length) != napi_ok || length > 1048576) {
        napi_throw_type_error(env, NULL, "invalid player reply");
        return NULL;
    }
    char *buffer = malloc(length + 1);
    if (!buffer) { napi_throw_error(env, NULL, "out of memory"); return NULL; }
    if (bridge && napi_get_value_string_utf8(env, arg, buffer, length + 1, &length) == napi_ok)
        SidraReply(bridge, buffer, (int)length);
    free(buffer);
    return NULL;
}

static napi_value init(napi_env env, napi_value exports) {
    napi_property_descriptor methods[] = {
        { .utf8name = "start", .method = start },
        { .utf8name = "reply", .method = reply }
    };
    napi_define_properties(env, exports, 2, methods);
    return exports;
}
NAPI_MODULE(sidra_cli, init)
