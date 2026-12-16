#import <AppKit/AppKit.h>

extern void dtcOnWillTerminate(void);

@interface DtcTerminationObserver : NSObject
- (void)willTerminate:(NSNotification *)notification;
@end

@implementation DtcTerminationObserver
- (void)willTerminate:(NSNotification *)notification {
	dtcOnWillTerminate();
}
@end

static DtcTerminationObserver *observer;

void registerTerminationHook(void) {
	observer = [[DtcTerminationObserver alloc] init];
	[[NSNotificationCenter defaultCenter]
		addObserver:observer
		selector:@selector(willTerminate:)
		name:NSApplicationWillTerminateNotification
		object:nil];
}
