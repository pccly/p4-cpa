use super::*;
use std::sync::atomic::{AtomicUsize, Ordering};

unsafe extern "C" fn record(
    ctx: *mut std::ffi::c_void,
    _: *const c_char,
    _: *const u8,
    _: usize,
    _: *mut CliproxyBuffer,
) -> i32 {
    (*(ctx as *const AtomicUsize)).fetch_add(1, Ordering::Relaxed);
    0
}

#[test]
fn callbacks_survive_host_table_reuse_and_stop_on_shutdown() {
    let calls = AtomicUsize::new(0);
    let mut host = CliproxyHostApi {
        abi_version: ABI_VERSION,
        host_ctx: ptr::from_ref(&calls).cast_mut().cast(),
        call: Some(record),
        free_buffer: None,
    };
    let mut plugin = CliproxyPluginApi {
        abi_version: 0,
        call: None,
        free_buffer: None,
        shutdown: None,
    };
    unsafe {
        assert_eq!(cliproxy_plugin_init(&host, ptr::null_mut()), 1);
        assert_eq!(cliproxy_plugin_init(&host, &mut plugin), 0);
        host.call = None;
        let invoke = plugin.call.unwrap();
        let run = move || {
            assert_eq!(
                invoke(
                    c"management.handle".as_ptr(),
                    ptr::null(),
                    0,
                    ptr::null_mut()
                ),
                0
            );
        };
        std::thread::scope(|s| {
            s.spawn(run);
            s.spawn(run);
        });
        assert_eq!(calls.load(Ordering::Relaxed), 4);
        plugin.shutdown.unwrap()();
        run();
        assert_eq!(calls.load(Ordering::Relaxed), 4);
        host.call = Some(record);
        assert_eq!(cliproxy_plugin_init(&host, &mut plugin), 0);
        run();
        assert_eq!(calls.load(Ordering::Relaxed), 6);
        assert_eq!(cliproxy_plugin_init(ptr::null(), &mut plugin), 0);
        run();
        assert_eq!(calls.load(Ordering::Relaxed), 6);
        assert_eq!(cliproxy_plugin_init(&host, &mut plugin), 0);
        host.call = None;
        assert_eq!(cliproxy_plugin_init(&host, &mut plugin), 0);
        run();
        assert_eq!(calls.load(Ordering::Relaxed), 6);
    }
}
