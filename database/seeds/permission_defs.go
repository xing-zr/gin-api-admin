package seeds

// PermDef 种子权限定义
type PermDef struct {
	Code     string
	Name     string
	Module   string
	PermType int8
	Sort     int
}

// APIDef 种子接口映射
type APIDef struct {
	Method      string
	PathPattern string
	PermCode    string
	Name        string
}

// SeedPermDefs 系统初始权限
var SeedPermDefs = []PermDef{
	{Code: "dashboard:view", Name: "工作台查看", Module: "dashboard", PermType: 1, Sort: 1},

	{Code: "system:user:list", Name: "用户查询", Module: "system:user", PermType: 1, Sort: 10},
	{Code: "system:user:create", Name: "用户新增", Module: "system:user", PermType: 2, Sort: 11},
	{Code: "system:user:update", Name: "用户编辑", Module: "system:user", PermType: 2, Sort: 12},
	{Code: "system:user:delete", Name: "用户删除", Module: "system:user", PermType: 2, Sort: 13},

	{Code: "system:role:list", Name: "角色查询", Module: "system:role", PermType: 1, Sort: 20},
	{Code: "system:role:create", Name: "角色新增", Module: "system:role", PermType: 2, Sort: 21},
	{Code: "system:role:update", Name: "角色编辑", Module: "system:role", PermType: 2, Sort: 22},
	{Code: "system:role:delete", Name: "角色删除", Module: "system:role", PermType: 2, Sort: 23},

	{Code: "system:menu:list", Name: "菜单查询", Module: "system:menu", PermType: 1, Sort: 30},
	{Code: "system:menu:create", Name: "菜单新增", Module: "system:menu", PermType: 2, Sort: 31},
	{Code: "system:menu:update", Name: "菜单编辑", Module: "system:menu", PermType: 2, Sort: 32},
	{Code: "system:menu:delete", Name: "菜单删除", Module: "system:menu", PermType: 2, Sort: 33},

	{Code: "system:dept:list", Name: "部门查询", Module: "system:dept", PermType: 1, Sort: 40},
	{Code: "system:dept:create", Name: "部门新增", Module: "system:dept", PermType: 2, Sort: 41},
	{Code: "system:dept:update", Name: "部门编辑", Module: "system:dept", PermType: 2, Sort: 42},
	{Code: "system:dept:delete", Name: "部门删除", Module: "system:dept", PermType: 2, Sort: 43},

	{Code: "system:loginlog:list", Name: "登录日志", Module: "system:loginlog", PermType: 1, Sort: 50},
	{Code: "system:oplog:list", Name: "操作日志", Module: "system:oplog", PermType: 1, Sort: 60},
	{Code: "system:runtimelog:view", Name: "系统日志", Module: "system:runtimelog", PermType: 1, Sort: 70},

	{Code: "system:permission:list", Name: "权限查询", Module: "system:permission", PermType: 1, Sort: 80},
	{Code: "system:permission:create", Name: "权限新增", Module: "system:permission", PermType: 2, Sort: 81},
	{Code: "system:permission:update", Name: "权限编辑", Module: "system:permission", PermType: 2, Sort: 82},
	{Code: "system:permission:delete", Name: "权限删除", Module: "system:permission", PermType: 2, Sort: 83},

	{Code: "system:api:list", Name: "接口查询", Module: "system:permission", PermType: 2, Sort: 91},
	{Code: "system:api:create", Name: "接口新增", Module: "system:permission", PermType: 2, Sort: 92},
	{Code: "system:api:update", Name: "接口编辑", Module: "system:permission", PermType: 2, Sort: 93},
	{Code: "system:api:delete", Name: "接口删除", Module: "system:permission", PermType: 2, Sort: 94},
}

// SeedAPIDefs 接口权限映射（path 与 Gin FullPath 一致）
var SeedAPIDefs = []APIDef{
	{Method: "GET", PathPattern: "/api/admin/users", PermCode: "system:user:list", Name: "用户列表"},
	{Method: "GET", PathPattern: "/api/admin/users/:id", PermCode: "system:user:list", Name: "用户详情"},
	{Method: "POST", PathPattern: "/api/admin/users", PermCode: "system:user:create", Name: "创建用户"},
	{Method: "PUT", PathPattern: "/api/admin/users/:id", PermCode: "system:user:update", Name: "更新用户"},
	{Method: "DELETE", PathPattern: "/api/admin/users/:id", PermCode: "system:user:delete", Name: "删除用户"},

	{Method: "GET", PathPattern: "/api/admin/roles", PermCode: "system:role:list", Name: "角色列表"},
	{Method: "GET", PathPattern: "/api/admin/roles/all", PermCode: "system:role:list", Name: "全部角色"},
	{Method: "GET", PathPattern: "/api/admin/roles/:id", PermCode: "system:role:list", Name: "角色详情"},
	{Method: "POST", PathPattern: "/api/admin/roles", PermCode: "system:role:create", Name: "创建角色"},
	{Method: "PUT", PathPattern: "/api/admin/roles/:id", PermCode: "system:role:update", Name: "更新角色"},
	{Method: "DELETE", PathPattern: "/api/admin/roles/:id", PermCode: "system:role:delete", Name: "删除角色"},

	{Method: "GET", PathPattern: "/api/admin/permissions/tree", PermCode: "system:role:list", Name: "权限树"},
	{Method: "GET", PathPattern: "/api/admin/permissions/flat", PermCode: "system:role:list", Name: "权限列表"},
	{Method: "GET", PathPattern: "/api/admin/permissions/all", PermCode: "system:permission:list", Name: "全部权限"},
	{Method: "GET", PathPattern: "/api/admin/permissions", PermCode: "system:permission:list", Name: "权限分页"},
	{Method: "GET", PathPattern: "/api/admin/permissions/:id", PermCode: "system:permission:list", Name: "权限详情"},
	{Method: "POST", PathPattern: "/api/admin/permissions", PermCode: "system:permission:create", Name: "创建权限"},
	{Method: "PUT", PathPattern: "/api/admin/permissions/:id", PermCode: "system:permission:update", Name: "更新权限"},
	{Method: "DELETE", PathPattern: "/api/admin/permissions/:id", PermCode: "system:permission:delete", Name: "删除权限"},

	{Method: "GET", PathPattern: "/api/admin/apis", PermCode: "system:api:list", Name: "接口分页"},
	{Method: "GET", PathPattern: "/api/admin/apis/:id", PermCode: "system:api:list", Name: "接口详情"},
	{Method: "POST", PathPattern: "/api/admin/apis", PermCode: "system:api:create", Name: "创建接口"},
	{Method: "PUT", PathPattern: "/api/admin/apis/:id", PermCode: "system:api:update", Name: "更新接口"},
	{Method: "DELETE", PathPattern: "/api/admin/apis/:id", PermCode: "system:api:delete", Name: "删除接口"},
	{Method: "POST", PathPattern: "/api/admin/apis/reload", PermCode: "system:api:update", Name: "重载接口路由"},

	{Method: "GET", PathPattern: "/api/admin/menus", PermCode: "system:menu:list", Name: "菜单树"},
	{Method: "GET", PathPattern: "/api/admin/menus/tree", PermCode: "system:menu:list", Name: "菜单树"},
	{Method: "GET", PathPattern: "/api/admin/menus/flat", PermCode: "system:menu:list", Name: "菜单扁平"},
	{Method: "GET", PathPattern: "/api/admin/menus/:id", PermCode: "system:menu:list", Name: "菜单详情"},
	{Method: "POST", PathPattern: "/api/admin/menus", PermCode: "system:menu:create", Name: "创建菜单"},
	{Method: "PUT", PathPattern: "/api/admin/menus/:id", PermCode: "system:menu:update", Name: "更新菜单"},
	{Method: "DELETE", PathPattern: "/api/admin/menus/:id", PermCode: "system:menu:delete", Name: "删除菜单"},

	{Method: "GET", PathPattern: "/api/admin/depts", PermCode: "system:dept:list", Name: "部门树"},
	{Method: "GET", PathPattern: "/api/admin/depts/tree", PermCode: "system:dept:list", Name: "部门树"},
	{Method: "GET", PathPattern: "/api/admin/depts/all", PermCode: "system:dept:list", Name: "全部部门"},
	{Method: "GET", PathPattern: "/api/admin/depts/:id", PermCode: "system:dept:list", Name: "部门详情"},
	{Method: "POST", PathPattern: "/api/admin/depts", PermCode: "system:dept:create", Name: "创建部门"},
	{Method: "PUT", PathPattern: "/api/admin/depts/:id", PermCode: "system:dept:update", Name: "更新部门"},
	{Method: "DELETE", PathPattern: "/api/admin/depts/:id", PermCode: "system:dept:delete", Name: "删除部门"},

	{Method: "GET", PathPattern: "/api/admin/login-logs", PermCode: "system:loginlog:list", Name: "登录日志"},
	{Method: "GET", PathPattern: "/api/admin/op-logs", PermCode: "system:oplog:list", Name: "操作日志"},
	{Method: "GET", PathPattern: "/api/admin/runtime-logs", PermCode: "system:runtimelog:view", Name: "系统日志列表"},
	{Method: "GET", PathPattern: "/api/admin/runtime-logs/content", PermCode: "system:runtimelog:view", Name: "系统日志内容"},
}
