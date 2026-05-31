package seeds

import (
	"errors"
	"log"

	"github.com/xing-zr/gin-api-admin/app/model"
	"github.com/xing-zr/gin-api-admin/internal/db"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// menuTree 初始化菜单树（ParentID 在入库时由递归写入）
type menuTree struct {
	Name      string
	Path      string
	Component string
	Icon      string
	Sort      int
	MenuType  int8
	Perms     string
	Children  []menuTree
}

// adminSeedMenuRoots 顶级菜单及子菜单（顺序即侧栏展示与 allMenuIDs 深度优先顺序）
var adminSeedMenuRoots = []menuTree{
	{Name: "工作台", Path: "/dashboard", Component: "dashboard/index", Icon: "Odometer", Sort: 1, MenuType: 2, Perms: "dashboard:view"},
	{
		Name: "系统管理", Path: "/system", Component: "Layout", Icon: "Setting", Sort: 10, MenuType: 1, Perms: "system",
		Children: []menuTree{
			{Name: "用户管理", Path: "/system/users", Component: "system/user/index", Icon: "User", Sort: 1, MenuType: 2, Perms: "system:user:list"},
			{Name: "角色管理", Path: "/system/roles", Component: "system/role/index", Icon: "UserFilled", Sort: 2, MenuType: 2, Perms: "system:role:list"},
			{Name: "菜单管理", Path: "/system/menus", Component: "system/menu/index", Icon: "Menu", Sort: 3, MenuType: 2, Perms: "system:menu:list"},
			{Name: "部门管理", Path: "/system/depts", Component: "system/dept/index", Icon: "OfficeBuilding", Sort: 4, MenuType: 2, Perms: "system:dept:list"},
			{Name: "权限管理", Path: "/system/permissions", Component: "system/permission/index", Icon: "Key", Sort: 5, MenuType: 2, Perms: "system:permission:list"},
			{Name: "登录日志", Path: "/system/login-logs", Component: "system/login-log/index", Icon: "Document", Sort: 6, MenuType: 2, Perms: "system:loginlog:list"},
			{Name: "操作日志", Path: "/system/op-logs", Component: "system/op-log/index", Icon: "List", Sort: 7, MenuType: 2, Perms: "system:oplog:list"},
			{Name: "系统日志", Path: "/system/runtime-logs", Component: "system/runtime-log/index", Icon: "FolderOpened", Sort: 8, MenuType: 2, Perms: "system:runtimelog:view"},
		},
	},
}

// rbacExtraMenus 旧库升级时补全的菜单（全新安装已在 adminSeedMenuRoots 中）
var rbacExtraMenus = []menuTree{
	{Name: "权限管理", Path: "/system/permissions", Component: "system/permission/index", Icon: "Key", Sort: 5, MenuType: 2, Perms: "system:permission:list"},
}

func upsertPermissions(tx *gorm.DB) (map[string]uint, error) {
	codeToID := make(map[string]uint)
	for _, d := range SeedPermDefs {
		var p model.AdminPermission
		err := tx.Where("code = ?", d.Code).First(&p).Error
		if err == gorm.ErrRecordNotFound {
			p = model.AdminPermission{
				Code: d.Code, Name: d.Name, Module: d.Module,
				PermType: d.PermType, Status: 1, Sort: d.Sort,
			}
			if err := tx.Create(&p).Error; err != nil {
				return nil, err
			}
		} else if err != nil {
			return nil, err
		} else {
			if err := tx.Model(&p).Updates(map[string]interface{}{
				"name": d.Name, "module": d.Module, "perm_type": d.PermType, "sort": d.Sort, "status": 1,
			}).Error; err != nil {
				return nil, err
			}
		}
		codeToID[d.Code] = p.ID
	}
	return codeToID, nil
}

func upsertAPIs(tx *gorm.DB, codeToID map[string]uint) error {
	for _, d := range SeedAPIDefs {
		pid, ok := codeToID[d.PermCode]
		if !ok {
			continue
		}
		var row model.AdminAPI
		err := tx.Where("method = ? AND path_pattern = ?", d.Method, d.PathPattern).First(&row).Error
		if err == gorm.ErrRecordNotFound {
			row = model.AdminAPI{
				Method: d.Method, PathPattern: d.PathPattern,
				PermissionID: pid, Name: d.Name, Status: 1,
			}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		} else {
			if err := tx.Model(&row).Updates(map[string]interface{}{
				"permission_id": pid, "name": d.Name, "status": 1,
			}).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func linkMenuPermissions(tx *gorm.DB, codeToID map[string]uint) error {
	var menus []model.AdminMenu
	if err := tx.Find(&menus).Error; err != nil {
		return err
	}
	for _, m := range menus {
		if m.Perms == "" {
			continue
		}
		pid, ok := codeToID[m.Perms]
		if !ok {
			continue
		}
		if err := tx.Model(&m).Update("permission_id", pid).Error; err != nil {
			return err
		}
	}
	return nil
}

func upsertRBACMenus(tx *gorm.DB, codeToID map[string]uint) error {
	var systemDir model.AdminMenu
	if err := tx.Where("path = ? AND menu_type = 1", "/system").First(&systemDir).Error; err != nil {
		return nil
	}
	for _, em := range rbacExtraMenus {
		var m model.AdminMenu
		err := tx.Where("path = ?", em.Path).First(&m).Error
		if err == gorm.ErrRecordNotFound {
			m = model.AdminMenu{
				ParentID: systemDir.ID, Name: em.Name, Path: em.Path, Component: em.Component,
				Icon: em.Icon, Sort: em.Sort, MenuType: em.MenuType, Perms: em.Perms,
			}
			if pid, ok := codeToID[em.Perms]; ok {
				m.PermissionID = &pid
			}
			if err := tx.Create(&m).Error; err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		updates := map[string]interface{}{
			"parent_id": systemDir.ID, "name": em.Name, "component": em.Component,
			"icon": em.Icon, "sort": em.Sort, "menu_type": em.MenuType, "perms": em.Perms,
		}
		if pid, ok := codeToID[em.Perms]; ok {
			updates["permission_id"] = pid
		}
		if err := tx.Model(&m).Updates(updates).Error; err != nil {
			return err
		}
	}
	return nil
}

func removeLegacyAPIMenu(tx *gorm.DB) error {
	var m model.AdminMenu
	err := tx.Where("path = ?", "/system/apis").First(&m).Error
	if err == gorm.ErrRecordNotFound {
		return nil
	}
	if err != nil {
		return err
	}
	var childN int64
	tx.Model(&model.AdminMenu{}).Where("parent_id = ?", m.ID).Count(&childN)
	if childN > 0 {
		return errors.New("请先删除接口管理菜单的子项")
	}
	return tx.Delete(&m).Error
}

func syncRolePermissionsFromMenus(tx *gorm.DB) error {
	var roles []model.AdminRole
	if err := tx.Preload("Menus").Preload("Permissions").Find(&roles).Error; err != nil {
		return err
	}
	var allPerms []model.AdminPermission
	if err := tx.Where("status = ?", 1).Find(&allPerms).Error; err != nil {
		return err
	}

	for i := range roles {
		r := &roles[i]
		if r.Code == "super_admin" {
			if err := tx.Model(r).Association("Permissions").Replace(allPerms); err != nil {
				return err
			}
			var rbacMenus []model.AdminMenu
			for _, em := range rbacExtraMenus {
				var m model.AdminMenu
				if err := tx.Where("path = ?", em.Path).First(&m).Error; err == nil {
					rbacMenus = append(rbacMenus, m)
				}
			}
			if len(rbacMenus) > 0 {
				_ = tx.Model(r).Association("Menus").Append(rbacMenus)
			}
			continue
		}
		if len(r.Permissions) > 0 {
			continue
		}
		permMap := make(map[uint]model.AdminPermission)
		for _, m := range r.Menus {
			if m.PermissionID != nil && *m.PermissionID > 0 {
				permMap[*m.PermissionID] = model.AdminPermission{ID: *m.PermissionID}
			}
			if m.Perms != "" {
				var p model.AdminPermission
				if err := tx.Where("code = ?", m.Perms).First(&p).Error; err == nil {
					permMap[p.ID] = p
				}
			}
		}
		var listPerms []model.AdminPermission
		for id := range permMap {
			var p model.AdminPermission
			if err := tx.First(&p, id).Error; err == nil && p.PermType == 1 {
				listPerms = append(listPerms, p)
			}
		}
		for _, lp := range listPerms {
			var siblings []model.AdminPermission
			tx.Where("module = ? AND status = 1", lp.Module).Find(&siblings)
			for _, s := range siblings {
				permMap[s.ID] = s
			}
		}
		perms := make([]model.AdminPermission, 0, len(permMap))
		for id := range permMap {
			perms = append(perms, model.AdminPermission{ID: id})
		}
		if len(perms) == 0 {
			continue
		}
		if err := tx.Model(r).Association("Permissions").Replace(perms); err != nil {
			return err
		}
	}
	return nil
}

// createAdminMenusDFS 按深度优先创建菜单并返回已插入行（含子树）
func createAdminMenusDFS(tx *gorm.DB, parentID uint, nodes []menuTree, codeToID map[string]uint) ([]model.AdminMenu, error) {
	var out []model.AdminMenu
	for i := range nodes {
		n := &nodes[i]
		m := model.AdminMenu{
			ParentID: parentID, Name: n.Name, Path: n.Path, Component: n.Component,
			Icon: n.Icon, Sort: n.Sort, MenuType: n.MenuType, Perms: n.Perms,
		}
		if pid, ok := codeToID[n.Perms]; ok {
			m.PermissionID = &pid
		}
		if err := tx.Create(&m).Error; err != nil {
			return nil, err
		}
		out = append(out, m)
		if len(n.Children) > 0 {
			sub, err := createAdminMenusDFS(tx, m.ID, n.Children, codeToID)
			if err != nil {
				return nil, err
			}
			out = append(out, sub...)
		}
	}
	return out, nil
}

func bootstrapAdmin(tx *gorm.DB, codeToID map[string]uint) error {
	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	createdMenus, err := createAdminMenusDFS(tx, 0, adminSeedMenuRoots, codeToID)
	if err != nil {
		return err
	}
	allMenuIDs := make([]uint, 0, len(createdMenus))
	for _, m := range createdMenus {
		allMenuIDs = append(allMenuIDs, m.ID)
	}
	role := model.AdminRole{Name: "超级管理员", Code: "super_admin", Remark: "内置角色", Status: 1}
	if err := tx.Create(&role).Error; err != nil {
		return err
	}
	var allMenus []model.AdminMenu
	if err := tx.Find(&allMenus, allMenuIDs).Error; err != nil {
		return err
	}
	if err := tx.Model(&role).Association("Menus").Replace(allMenus); err != nil {
		return err
	}
	var allPerms []model.AdminPermission
	if err := tx.Where("status = ?", 1).Find(&allPerms).Error; err != nil {
		return err
	}
	if err := tx.Model(&role).Association("Permissions").Replace(allPerms); err != nil {
		return err
	}
	u := model.AdminUser{
		Username: "admin",
		Password: string(hash),
		Nickname: "管理员",
		Status:   1,
	}
	if err := tx.Create(&u).Error; err != nil {
		return err
	}
	return tx.Model(&u).Association("Roles").Append(&role)
}

// AdminSeed 初始化/同步 RBAC 数据；首次执行时额外创建 admin 账号（可重复执行）
func (Seeds) AdminSeed() {
	var createdAdmin bool
	err := db.DB.Transaction(func(tx *gorm.DB) error {
		codeToID, err := upsertPermissions(tx)
		if err != nil {
			return err
		}
		if err := upsertAPIs(tx, codeToID); err != nil {
			return err
		}

		var adminN int64
		if err := tx.Model(&model.AdminUser{}).Where("username = ?", "admin").Count(&adminN).Error; err != nil {
			return err
		}
		if adminN == 0 {
			if err := bootstrapAdmin(tx, codeToID); err != nil {
				return err
			}
			createdAdmin = true
		}

		if err := upsertRBACMenus(tx, codeToID); err != nil {
			return err
		}
		if err := removeLegacyAPIMenu(tx); err != nil {
			return err
		}
		if err := linkMenuPermissions(tx, codeToID); err != nil {
			return err
		}
		return syncRolePermissionsFromMenus(tx)
	})
	if err != nil {
		log.Fatalf("[seed] AdminSeed: %v", err)
	}
	if createdAdmin {
		log.Println("[seed] AdminSeed ok: admin / admin123")
		return
	}
	log.Println("[seed] AdminSeed ok (RBAC synced)")
}
