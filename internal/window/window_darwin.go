package window

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>

static void hideButtons(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		for (NSWindow *w in [NSApp windows]) {
			[[w standardWindowButton:NSWindowCloseButton] setHidden:YES];
			[[w standardWindowButton:NSWindowMiniaturizeButton] setHidden:YES];
			[[w standardWindowButton:NSWindowZoomButton] setHidden:YES];
		}
	});
}
*/
import "C"

func hideButtons() {
	C.hideButtons()
}
