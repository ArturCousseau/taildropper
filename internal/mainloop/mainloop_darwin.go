package mainloop

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>

// runApp serves AppKit on the main thread without a Dock icon or menu bar.
static void runApp(void) {
	[NSApplication sharedApplication];
	[NSApp setActivationPolicy:NSApplicationActivationPolicyProhibited];
	[NSApp run];
}
*/
import "C"

func run(f func()) {
	go f()
	C.runApp()
}
