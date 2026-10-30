// Package modules 汇总框架内置模块。每个内置模块在自己的 init() 里调用 core.RegisterBuiltin，
// 并在此文件加一行空导入，例如：
//
//	_ "nexadmin/modules/system/user"
//
// 这样 core 不需要反向依赖 modules（避免循环引用），main.go 也不用改。
package modules

import (
	_ "nexidentity/modules/about"
	_ "nexidentity/modules/ai"
	_ "nexidentity/modules/apimonitor"
	_ "nexidentity/modules/cachemonitor"
	_ "nexidentity/modules/clienterror"
	_ "nexidentity/modules/dashboard"
	_ "nexidentity/modules/exportcenter"
	_ "nexidentity/modules/file"
	_ "nexidentity/modules/log"
	_ "nexidentity/modules/message"
	_ "nexidentity/modules/notice"
	_ "nexidentity/modules/online"
	_ "nexidentity/modules/openapi"
	_ "nexidentity/modules/plugin"
	_ "nexidentity/modules/profile"
	_ "nexidentity/modules/recycle"
	_ "nexidentity/modules/region"
	_ "nexidentity/modules/sendlog"
	_ "nexidentity/modules/servermonitor"
	_ "nexidentity/modules/sso"
	_ "nexidentity/modules/system/backup"
	_ "nexidentity/modules/system/config"
	_ "nexidentity/modules/system/dept"
	_ "nexidentity/modules/system/dict"
	_ "nexidentity/modules/system/language"
	_ "nexidentity/modules/system/menu"
	_ "nexidentity/modules/system/post"
	_ "nexidentity/modules/system/role"
	_ "nexidentity/modules/system/tenant"
	_ "nexidentity/modules/system/user"
)
