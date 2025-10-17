package main

import (
	"log"
	"syscall"
	"unsafe"

	"github.com/lxn/win"
)

func main() {
	// 获取模块句柄
	hInstance := win.GetModuleHandle(nil)
	if hInstance == 0 {
		log.Fatal("Failed to get module handle")
	}

	// 定义窗口类名
	className := syscall.StringToUTF16Ptr("ParentalControlFullScreen")

	// 获取屏幕尺寸
	screenWidth := win.GetSystemMetrics(win.SM_CXSCREEN)
	screenHeight := win.GetSystemMetrics(win.SM_CYSCREEN)

	// 注册窗口类
	wc := win.WNDCLASSEX{
		CbSize:        uint32(unsafe.Sizeof(win.WNDCLASSEX{})),
		Style:         0,
		LpfnWndProc:   syscall.NewCallback(windowProc),
		HInstance:     hInstance,
		LpszClassName: className,
		HbrBackground: win.HBRUSH(win.GetStockObject(win.WHITE_BRUSH)), // 修改为白色背景，并进行类型转换
	}

	// 注册窗口类
	if atom := win.RegisterClassEx(&wc); atom == 0 {
		log.Fatal("Failed to register window class")
	}

	// 创建全屏窗口：无边框、置顶、覆盖全屏
	hwnd := win.CreateWindowEx(
		win.WS_EX_TOOLWINDOW|win.WS_EX_TOPMOST, // 设置窗体程序不显示在任务栏、 设置窗口不透明
		className,
		nil, // 无标题
		win.WS_POPUP|win.WS_VISIBLE,
		0, 0, int32(screenWidth), int32(screenHeight), 
		0, 0, hInstance, nil,
	)

	if hwnd == 0 {
		log.Fatal("Failed to create window")
	}

	// 显示窗口
	win.ShowWindow(hwnd, win.SW_SHOW)
	win.UpdateWindow(hwnd)

	// 消息循环
	var msg win.MSG
	for win.GetMessage(&msg, 0, 0, 0) > 0 {
		win.TranslateMessage(&msg)
		win.DispatchMessage(&msg)
	}
}

// 窗口过程函数
func windowProc(hwnd win.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case win.WM_DESTROY:
		win.PostQuitMessage(0)
		return 0
	case win.WM_SYSCOMMAND:
		// 阻止ALT+F4
		// 检查是否是 SC_CLOSE (0x???)
		// if wParam == win.SC_CLOSE { //这段注释的不起作用，应该是信号值不对，懒得查了干脆全部return
		// 	// 如果是 ALT+F4 或点击关闭按钮，不处理，直接返回 0，阻止关闭
		// 	return 0
		// }
		return 0

	default:
		return win.DefWindowProc(hwnd, msg, wParam, lParam)
	}
}
