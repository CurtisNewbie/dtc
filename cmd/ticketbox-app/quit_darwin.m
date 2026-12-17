#import <AppKit/AppKit.h>

extern void ticketboxOnWillTerminate(void);

@interface TicketboxTerminationObserver : NSObject
- (void)willTerminate:(NSNotification *)notification;
@end

@implementation TicketboxTerminationObserver
- (void)willTerminate:(NSNotification *)notification {
	ticketboxOnWillTerminate();
}
@end

static TicketboxTerminationObserver *observer;

void registerTerminationHook(void) {
	observer = [[TicketboxTerminationObserver alloc] init];
	[[NSNotificationCenter defaultCenter]
		addObserver:observer
		selector:@selector(willTerminate:)
		name:NSApplicationWillTerminateNotification
		object:nil];
}
