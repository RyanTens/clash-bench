// Cocoa glue for the macOS desktop window (see desktop_darwin.go).
//
// The webview library creates a bare NSApplication + WKWebView. A real Mac
// app additionally needs:
//   - a main menu, otherwise ⌘C/⌘V/⌘A/⌘Q do nothing (pasting a subscription
//     URL would be impossible);
//   - JavaScript alert()/confirm() panels, otherwise WKWebView silently makes
//     confirm() return false (deleting reports would never work), plus a
//     working file-open panel (see CBUIDelegate);
//   - a graceful quit path: ⌘Q, Dock "Quit" and logout all go through
//     -[NSApp terminate:], which would exit() immediately and orphan a running
//     mihomo child. We cancel that and stop the run loop instead, so Go can
//     clean up and exit normally.

#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>
#import <objc/runtime.h>
#include "_cgo_export.h"

static NSApplicationTerminateReply cbShouldTerminate(id self, SEL _cmd, NSApplication *app) {
  cbGoQuit();
  return NSTerminateCancel;
}

static NSMenuItem *addItem(NSMenu *menu, NSString *title, SEL action, NSString *key) {
  NSMenuItem *item = [menu addItemWithTitle:title action:action keyEquivalent:key];
  return item;
}

void cbInstallMenu(const char *cName) {
  NSString *name = [NSString stringWithUTF8String:cName];
  NSMenu *bar = [NSMenu new];

  // Application menu
  NSMenuItem *appItem = [NSMenuItem new];
  NSMenu *appMenu = [NSMenu new];
  addItem(appMenu, [@"关于 " stringByAppendingString:name], @selector(orderFrontStandardAboutPanel:), @"");
  [appMenu addItem:[NSMenuItem separatorItem]];
  addItem(appMenu, [@"隐藏 " stringByAppendingString:name], @selector(hide:), @"h");
  NSMenuItem *hideOthers = addItem(appMenu, @"隐藏其他", @selector(hideOtherApplications:), @"h");
  hideOthers.keyEquivalentModifierMask = NSEventModifierFlagOption | NSEventModifierFlagCommand;
  addItem(appMenu, @"全部显示", @selector(unhideAllApplications:), @"");
  [appMenu addItem:[NSMenuItem separatorItem]];
  addItem(appMenu, [@"退出 " stringByAppendingString:name], @selector(terminate:), @"q");
  appItem.submenu = appMenu;
  [bar addItem:appItem];

  // Edit menu (routes ⌘X/⌘C/⌘V/⌘A to the focused WKWebView via the responder chain)
  NSMenuItem *editItem = [NSMenuItem new];
  NSMenu *edit = [[NSMenu alloc] initWithTitle:@"编辑"];
  addItem(edit, @"撤销", @selector(undo:), @"z");
  addItem(edit, @"重做", @selector(redo:), @"Z");
  [edit addItem:[NSMenuItem separatorItem]];
  addItem(edit, @"剪切", @selector(cut:), @"x");
  addItem(edit, @"拷贝", @selector(copy:), @"c");
  addItem(edit, @"粘贴", @selector(paste:), @"v");
  addItem(edit, @"全选", @selector(selectAll:), @"a");
  editItem.submenu = edit;
  [bar addItem:editItem];

  // View menu
  NSMenuItem *viewItem = [NSMenuItem new];
  NSMenu *view = [[NSMenu alloc] initWithTitle:@"显示"];
  addItem(view, @"重新载入", @selector(reload:), @"r");
  viewItem.submenu = view;
  [bar addItem:viewItem];

  // Window menu
  NSMenuItem *winItem = [NSMenuItem new];
  NSMenu *win = [[NSMenu alloc] initWithTitle:@"窗口"];
  addItem(win, @"最小化", @selector(performMiniaturize:), @"m");
  addItem(win, @"缩放", @selector(performZoom:), @"");
  addItem(win, @"关闭", @selector(performClose:), @"w");
  winItem.submenu = win;
  [bar addItem:winItem];

  NSApp.mainMenu = bar;
  NSApp.windowsMenu = win;

  id appDelegate = NSApp.delegate;
  if (appDelegate) {
    Class cls = object_getClass(appDelegate);
    SEL sel = @selector(applicationShouldTerminate:);
    if (!class_addMethod(cls, sel, (IMP)cbShouldTerminate, "Q@:@")) {
      class_replaceMethod(cls, sel, (IMP)cbShouldTerminate, "Q@:@");
    }
  }
}

// The webview library assigns an autoreleased UI delegate, but
// WKWebView.UIDelegate is a weak property, so that delegate is deallocated
// right away and its <input type=file> panel stops working. We install our
// own delegate, kept alive by a strong static reference.
@interface CBUIDelegate : NSObject <WKUIDelegate>
@end

@implementation CBUIDelegate

- (void)webView:(WKWebView *)webView
    runOpenPanelWithParameters:(WKOpenPanelParameters *)parameters
              initiatedByFrame:(WKFrameInfo *)frame
             completionHandler:(void (^)(NSArray<NSURL *> *))completionHandler {
  NSOpenPanel *panel = [NSOpenPanel openPanel];
  panel.canChooseFiles = YES;
  panel.canChooseDirectories = parameters.allowsDirectories;
  panel.allowsMultipleSelection = parameters.allowsMultipleSelection;
  [panel beginSheetModalForWindow:webView.window
                completionHandler:^(NSModalResponse result) {
                  completionHandler(result == NSModalResponseOK ? panel.URLs : nil);
                }];
}

- (void)webView:(WKWebView *)webView
    runJavaScriptAlertPanelWithMessage:(NSString *)message
                      initiatedByFrame:(WKFrameInfo *)frame
                     completionHandler:(void (^)(void))completionHandler {
  NSAlert *alert = [NSAlert new];
  alert.messageText = message ?: @"";
  [alert addButtonWithTitle:@"好"];
  [alert beginSheetModalForWindow:webView.window
                completionHandler:^(NSModalResponse r) {
                  completionHandler();
                }];
}

- (void)webView:(WKWebView *)webView
    runJavaScriptConfirmPanelWithMessage:(NSString *)message
                        initiatedByFrame:(WKFrameInfo *)frame
                       completionHandler:(void (^)(BOOL))completionHandler {
  NSAlert *alert = [NSAlert new];
  alert.messageText = message ?: @"";
  [alert addButtonWithTitle:@"确定"];
  [alert addButtonWithTitle:@"取消"];
  [alert beginSheetModalForWindow:webView.window
                completionHandler:^(NSModalResponse r) {
                  completionHandler(r == NSAlertFirstButtonReturn);
                }];
}

@end

static CBUIDelegate *gUIDelegate;

static WKWebView *findWebView(NSView *view) {
  if ([view isKindOfClass:[WKWebView class]]) {
    return (WKWebView *)view;
  }
  for (NSView *sub in view.subviews) {
    WKWebView *found = findWebView(sub);
    if (found) {
      return found;
    }
  }
  return nil;
}

void cbPatchWebView(void *windowPtr) {
  NSWindow *window = (__bridge NSWindow *)windowPtr;
  window.minSize = NSMakeSize(900, 600);
  WKWebView *webView = findWebView(window.contentView);
  if (!webView) {
    return;
  }
  gUIDelegate = [CBUIDelegate new];
  webView.UIDelegate = gUIDelegate;
}
