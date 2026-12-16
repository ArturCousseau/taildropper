package notify

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Foundation -framework UserNotifications
#import <Foundation/Foundation.h>
#import <UserNotifications/UserNotifications.h>

// notify returns 0 on success, or -1 outside an app bundle, where the
// notification center is not available.
static int notify(const char *title, const char *body) {
	if ([[NSBundle mainBundle] bundleIdentifier] == nil) {
		return -1;
	}
	NSString *t = [NSString stringWithUTF8String:title];
	NSString *b = [NSString stringWithUTF8String:body];
	UNUserNotificationCenter *center = [UNUserNotificationCenter currentNotificationCenter];
	// Asks for permission the first time; later calls return the saved answer.
	[center requestAuthorizationWithOptions:UNAuthorizationOptionAlert
	                      completionHandler:^(BOOL granted, NSError *error) {
		if (!granted) {
			return;
		}
		UNMutableNotificationContent *content = [[UNMutableNotificationContent alloc] init];
		content.title = t;
		content.body = b;
		UNNotificationRequest *request = [UNNotificationRequest requestWithIdentifier:[[NSUUID UUID] UUIDString]
		                                                                      content:content
		                                                                      trigger:nil];
		[center addNotificationRequest:request withCompletionHandler:nil];
	}];
	return 0;
}
*/
import "C"

import (
	"errors"
	"unsafe"
)

func send(title, body string) error {
	ct, cb := C.CString(title), C.CString(body)
	defer C.free(unsafe.Pointer(ct))
	defer C.free(unsafe.Pointer(cb))
	if C.notify(ct, cb) != 0 {
		return errors.New("notifications need the app bundle")
	}
	return nil
}
