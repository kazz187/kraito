#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>

// Minimal NSDraggingSource implementation
@interface KraitoDragSource : NSObject <NSDraggingSource>
@end

@implementation KraitoDragSource

- (NSDragOperation)draggingSession:(NSDraggingSession *)session
    sourceOperationMaskForDraggingContext:(NSDraggingContext)context {
    return NSDragOperationCopy;
}

@end

static KraitoDragSource *sharedSource = nil;

// Recursively find WKWebView in the view hierarchy
static WKWebView *findWKWebView(NSView *view) {
    if ([view isKindOfClass:[WKWebView class]]) {
        return (WKWebView *)view;
    }
    for (NSView *subview in view.subviews) {
        WKWebView *found = findWKWebView(subview);
        if (found) return found;
    }
    return nil;
}

void StartNativeFileDrag(const char *filePath) {
    NSString *path = [NSString stringWithUTF8String:filePath];

    dispatch_async(dispatch_get_main_queue(), ^{
        if (!sharedSource) {
            sharedSource = [[KraitoDragSource alloc] init];
        }

        NSWindow *window = [[NSApplication sharedApplication] keyWindow];
        if (!window) return;

        WKWebView *webView = findWKWebView(window.contentView);
        if (!webView) return;

        NSURL *fileURL = [NSURL fileURLWithPath:path];
        if (![[NSFileManager defaultManager] fileExistsAtPath:path]) return;

        NSDraggingItem *dragItem =
            [[NSDraggingItem alloc] initWithPasteboardWriter:fileURL];

        // Use the file's icon as drag image
        NSImage *icon = [[NSWorkspace sharedWorkspace] iconForFile:path];
        [icon setSize:NSMakeSize(48, 48)];

        NSPoint mouseLoc = [NSEvent mouseLocation];
        NSPoint windowLoc = [window convertPointFromScreen:mouseLoc];
        NSPoint viewLoc = [webView convertPoint:windowLoc fromView:nil];

        [dragItem setDraggingFrame:NSMakeRect(viewLoc.x - 24, viewLoc.y - 24,
                                              48, 48)
                          contents:icon];

        NSEvent *event = [NSEvent
            mouseEventWithType:NSEventTypeLeftMouseDragged
                      location:windowLoc
                 modifierFlags:0
                     timestamp:[[NSProcessInfo processInfo] systemUptime]
                  windowNumber:window.windowNumber
                       context:nil
                   eventNumber:0
                    clickCount:1
                      pressure:1.0];

        [webView beginDraggingSessionWithItems:@[ dragItem ]
                                         event:event
                                        source:sharedSource];
    });
}
