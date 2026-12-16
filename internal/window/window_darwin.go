package window

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>

static void prepare(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		[NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];
		for (NSWindow *w in [NSApp windows]) {
			[[w standardWindowButton:NSWindowCloseButton] setHidden:YES];
			[[w standardWindowButton:NSWindowMiniaturizeButton] setHidden:YES];
			[[w standardWindowButton:NSWindowZoomButton] setHidden:YES];
		}
	});
}
*/
import "C"

func prepare() {
	C.prepare()
}
