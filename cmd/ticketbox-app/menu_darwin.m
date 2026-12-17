#import <AppKit/AppKit.h>

static NSMenu *editMenu;

void ticketboxInstallMainMenu(void) {
	NSMenu *mainMenu = [[NSMenu alloc] initWithTitle:@"Main"];
	NSMenuItem *appItem = [[NSMenuItem alloc] init];
	[appItem setSubmenu:[[NSMenu alloc] initWithTitle:@""]];
	[mainMenu addItem:appItem];
	NSMenuItem *editItem = [[NSMenuItem alloc] init];
	editMenu = [[NSMenu alloc] initWithTitle:@"Edit"];
	[editItem setSubmenu:editMenu];
	[mainMenu addItem:editItem];
	[NSApp setMainMenu:mainMenu];
}

void ticketboxAddEditMenuItem(const char *title, const char *selector, const char *key, unsigned long modifiers) {
	NSMenuItem *item = [[NSMenuItem alloc]
		initWithTitle:[NSString stringWithUTF8String:title]
		action:NSSelectorFromString([NSString stringWithUTF8String:selector])
		keyEquivalent:[NSString stringWithUTF8String:key]];
	[item setKeyEquivalentModifierMask:(NSEventModifierFlags)modifiers];
	[item setTarget:nil];
	[editMenu addItem:item];
}

void ticketboxAddEditMenuSeparator(void) {
	[editMenu addItem:[NSMenuItem separatorItem]];
}
