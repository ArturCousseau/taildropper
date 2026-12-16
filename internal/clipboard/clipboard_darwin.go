package clipboard

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>
#include <stdlib.h>
#include <string.h>

typedef struct {
	char **files;
	int nfiles;
	void *png;
	int npng;
	char *text;
} pasteboard;

// AppKit objects belong to the main thread; Wails calls bound methods from
// other threads.
static void onMain(dispatch_block_t block) {
	if ([NSThread isMainThread]) {
		block();
	} else {
		dispatch_sync(dispatch_get_main_queue(), block);
	}
}

static pasteboard readPasteboard(void) {
	__block pasteboard out = {0};
	onMain(^{
		@autoreleasepool {
			NSPasteboard *pb = [NSPasteboard generalPasteboard];

			NSArray<NSURL *> *urls = [pb readObjectsForClasses:@[ [NSURL class] ]
			                                           options:@{NSPasteboardURLReadingFileURLsOnlyKey : @YES}];
			if (urls.count > 0) {
				out.files = malloc(sizeof(char *) * urls.count);
				for (NSURL *u in urls) {
					out.files[out.nfiles++] = strdup(u.path.fileSystemRepresentation);
				}
				return;
			}

			NSData *png = [pb dataForType:NSPasteboardTypePNG];
			if (png == nil) {
				NSData *tiff = [pb dataForType:NSPasteboardTypeTIFF];
				if (tiff != nil) {
					NSBitmapImageRep *rep = [NSBitmapImageRep imageRepWithData:tiff];
					png = [rep representationUsingType:NSBitmapImageFileTypePNG properties:@{}];
				}
			}
			if (png.length > 0) {
				out.npng = (int)png.length;
				out.png = malloc(png.length);
				memcpy(out.png, png.bytes, png.length);
				return;
			}

			NSString *text = [pb stringForType:NSPasteboardTypeString];
			if (text.length > 0) {
				out.text = strdup(text.UTF8String);
			}
		}
	});
	return out;
}

static void writeText(const char *text) {
	onMain(^{
		@autoreleasepool {
			NSPasteboard *pb = [NSPasteboard generalPasteboard];
			[pb clearContents];
			[pb setString:[NSString stringWithUTF8String:text] forType:NSPasteboardTypeString];
		}
	});
}

static void freePasteboard(pasteboard p) {
	for (int i = 0; i < p.nfiles; i++) {
		free(p.files[i]);
	}
	free(p.files);
	free(p.png);
	free(p.text);
}
*/
import "C"

import "unsafe"

func read() (Content, error) {
	p := C.readPasteboard()
	defer C.freePasteboard(p)

	var c Content
	if p.nfiles > 0 {
		for _, f := range unsafe.Slice(p.files, int(p.nfiles)) {
			c.Files = append(c.Files, C.GoString(f))
		}
	}
	if p.npng > 0 {
		c.PNG = C.GoBytes(p.png, p.npng)
	}
	if p.text != nil {
		c.Text = C.GoString(p.text)
	}
	return c, nil
}

func writeText(text string) error {
	cs := C.CString(text)
	defer C.free(unsafe.Pointer(cs))
	C.writeText(cs)
	return nil
}
