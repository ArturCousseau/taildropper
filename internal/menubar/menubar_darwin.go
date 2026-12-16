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

// setup adds the menu bar icon and, when keyCode >= 0, registers the
// shortcut. modifiers uses Carbon's bits; key is the menu's key equivalent.
static void setup(const char *folder, const void *icon, int iconLen, int keyCode, int modifiers, const char *key) {
	NSString *receiving = [NSString stringWithFormat:@"Receiving in %@", [NSString stringWithUTF8String:folder]];
	NSData *iconData = [NSData dataWithBytes:icon length:iconLen];
	NSString *keyEquivalent = [NSString stringWithUTF8String:key];
	dispatch_async(dispatch_get_main_queue(), ^{
		target = [[TDMenuTarget alloc] init];

		statusItem = [[NSStatusBar systemStatusBar] statusItemWithLength:NSVariableStatusItemLength];
		NSImage *image = [[NSImage alloc] initWithData:iconData];
		image.size = NSMakeSize(18, 18);
		image.template = YES;
		statusItem.button.image = image;
		statusItem.button.toolTip = @"taildropper";

		NSMenu *menu = [[NSMenu alloc] init];
		menu.autoenablesItems = NO;

		NSMenuItem *open = [[NSMenuItem alloc] initWithTitle:@"Send Files…" action:@selector(open:) keyEquivalent:@""];
		open.target = target;
		if (keyCode >= 0) {
			NSEventModifierFlags flags = 0;
			if (modifiers & controlKey) flags |= NSEventModifierFlagControl;
			if (modifiers & optionKey) flags |= NSEventModifierFlagOption;
			if (modifiers & shiftKey) flags |= NSEventModifierFlagShift;
			if (modifiers & cmdKey) flags |= NSEventModifierFlagCommand;
			open.keyEquivalent = keyEquivalent;
			open.keyEquivalentModifierMask = flags;
		}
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

		if (keyCode < 0) {
			return;
		}
		// Carbon hot keys need no Accessibility permission.
		EventTypeSpec spec = {kEventClassKeyboard, kEventHotKeyPressed};
		InstallApplicationEventHandler(&onHotKey, 1, &spec, NULL, NULL);
		EventHotKeyID id = {'tdrp', 1};
		EventHotKeyRef ref;
		OSStatus err = RegisterEventHotKey(keyCode, modifiers, id, GetApplicationEventTarget(), 0, &ref);
		if (err != noErr) {
			NSLog(@"can't register the shortcut (error %d): another app may be using it", (int)err);
		}
	});
}
*/
import "C"

import (
	_ "embed"
	"os"
	"strings"
	"unsafe"

	"github.com/ArturCousseau/taildropper/internal/shortcut"
)

// icon is the menu bar icon, rendered from design/menubar.svg.
//
//go:embed icon.png
var icon []byte

func setup(dir string, sc *shortcut.Shortcut) {
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(dir, home+"/") {
		dir = "~" + strings.TrimPrefix(dir, home)
	}
	keyCode, modifiers, key := -1, 0, ""
	if sc != nil {
		keyCode, modifiers, key = sc.KeyCode, sc.Modifiers, sc.Key
		if key == "space" {
			key = " "
		}
	}

	cdir, ckey := C.CString(dir), C.CString(key)
	defer C.free(unsafe.Pointer(cdir))
	defer C.free(unsafe.Pointer(ckey))
	C.setup(cdir, unsafe.Pointer(&icon[0]), C.int(len(icon)), C.int(keyCode), C.int(modifiers), ckey)
}
