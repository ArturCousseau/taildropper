package menubar

/*
#cgo CFLAGS: -x objective-c -fobjc-arc -mmacosx-version-min=11.0
#cgo LDFLAGS: -framework AppKit -framework Carbon
#import <AppKit/AppKit.h>
#import <Carbon/Carbon.h>
#include <stdlib.h>

// openWindow starts a new instance of this app, which opens the window. A
// new instance is needed because this one, the receiver, has no window.
static void openWindow(void) {
	NSWorkspaceOpenConfiguration *config = [NSWorkspaceOpenConfiguration configuration];
	config.createsNewApplicationInstance = YES;
	config.activates = YES;
	[[NSWorkspace sharedWorkspace] openApplicationAtURL:[[NSBundle mainBundle] bundleURL]
	                                      configuration:config
	                                  completionHandler:nil];
}

@interface TDMenuTarget : NSObject
@end

@implementation TDMenuTarget
- (void)open:(id)sender {
	openWindow();
}
- (void)quit:(id)sender {
	// A clean exit: launchd only restarts the receiver after a crash.
	[NSApp terminate:nil];
}
@end

static OSStatus onHotKey(EventHandlerCallRef next, EventRef event, void *data) {
	openWindow();
	return noErr;
}

static TDMenuTarget *target;
static NSStatusItem *statusItem;

static void setup(const char *folder) {
	NSString *receiving = [NSString stringWithFormat:@"Receiving in %@", [NSString stringWithUTF8String:folder]];
	dispatch_async(dispatch_get_main_queue(), ^{
		target = [[TDMenuTarget alloc] init];

		statusItem = [[NSStatusBar systemStatusBar] statusItemWithLength:NSVariableStatusItemLength];
		NSImage *image = nil;
		if (@available(macOS 11.0, *)) {
			image = [NSImage imageWithSystemSymbolName:@"tray.and.arrow.down" accessibilityDescription:@"taildropper"];
		}
		if (image != nil) {
			image.template = YES;
			statusItem.button.image = image;
		} else {
			statusItem.button.title = @"taildropper";
		}

		NSEventModifierFlags hyperShift = NSEventModifierFlagControl | NSEventModifierFlagOption |
		                                  NSEventModifierFlagShift | NSEventModifierFlagCommand;
		NSMenu *menu = [[NSMenu alloc] init];
		menu.autoenablesItems = NO;

		NSMenuItem *open = [[NSMenuItem alloc] initWithTitle:@"Send Files…" action:@selector(open:) keyEquivalent:@"c"];
		open.keyEquivalentModifierMask = hyperShift;
		open.target = target;
		[menu addItem:open];

		[menu addItem:[NSMenuItem separatorItem]];
		NSMenuItem *info = [[NSMenuItem alloc] initWithTitle:receiving action:nil keyEquivalent:@""];
		info.enabled = NO;
		[menu addItem:info];
		[menu addItem:[NSMenuItem separatorItem]];

		NSMenuItem *quit = [[NSMenuItem alloc] initWithTitle:@"Quit taildropper" action:@selector(quit:) keyEquivalent:@"q"];
		quit.target = target;
		[menu addItem:quit];
		statusItem.menu = menu;

		// Carbon hot keys need no Accessibility permission.
		EventTypeSpec spec = {kEventClassKeyboard, kEventHotKeyPressed};
		InstallApplicationEventHandler(&onHotKey, 1, &spec, NULL, NULL);
		EventHotKeyID id = {'tdrp', 1};
		EventHotKeyRef ref;
		OSStatus err = RegisterEventHotKey(kVK_ANSI_C, controlKey | optionKey | shiftKey | cmdKey, id,
		                                   GetApplicationEventTarget(), 0, &ref);
		if (err != noErr) {
			NSLog(@"can't register the shortcut (error %d): another app may be using it", (int)err);
		}
	});
}
*/
import "C"

import (
	"os"
	"strings"
	"unsafe"
)

func setup(dir string) {
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(dir, home+"/") {
		dir = "~" + strings.TrimPrefix(dir, home)
	}
	cs := C.CString(dir)
	defer C.free(unsafe.Pointer(cs))
	C.setup(cs)
}
