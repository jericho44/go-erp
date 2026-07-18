package seeders

import (
	auth "go-boilerplate/internal/modules/auth/entity"
	example "go-boilerplate/internal/modules/example/entity"
	company "go-boilerplate/internal/modules/company/entity"
	master "go-boilerplate/internal/modules/master/entity"
	finance "go-boilerplate/internal/modules/finance/entity"
	settings "go-boilerplate/internal/modules/settings/entity"
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/logger"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// SeedDatabase seeds the database with initial standard default data (Idempotent)
func SeedDatabase(db *gorm.DB) error {
	logger.Info("Starting database seeding...")

	// 1. Seed Permissions (Rule 61: Idempotent)
	permissionsList := []auth.Permission{
		{Name: "create_example", Description: "Ability to create examples"},
		{Name: "read_example", Description: "Ability to view examples"},
		{Name: "update_example", Description: "Ability to modify examples"},
		{Name: "delete_example", Description: "Ability to soft-delete examples"},

		// Company Module
		{Name: "company.view", Description: "View company profile and organizational structures"},
		{Name: "company.create", Description: "Create company resources"},
		{Name: "company.update", Description: "Update company details"},
		{Name: "company.delete", Description: "Delete company resources"},

		// Employee Module
		{Name: "employee.view", Description: "View employee profiles"},
		{Name: "employee.create", Description: "Create employee profiles"},
		{Name: "employee.update", Description: "Update employee profiles"},
		{Name: "employee.delete", Description: "Delete employee profiles"},

		// Master Data Module
		{Name: "master.view", Description: "View master data list"},
		{Name: "master.create", Description: "Create master data"},
		{Name: "master.update", Description: "Update master data"},
		{Name: "master.delete", Description: "Delete master data"},

		// Inventory Module
		{Name: "inventory.view", Description: "View inventory products and stocks"},
		{Name: "inventory.create", Description: "Create inventory elements or adjustments"},
		{Name: "inventory.update", Description: "Modify inventory values"},
		{Name: "inventory.delete", Description: "Delete inventory elements"},

		// Purchasing Module
		{Name: "purchase.view", Description: "View purchasing documents"},
		{Name: "purchase.create", Description: "Create purchasing requests or orders"},
		{Name: "purchase.update", Description: "Update purchasing details"},
		{Name: "purchase.delete", Description: "Delete purchasing details"},

		// Sales Module
		{Name: "sales.view", Description: "View sales documents"},
		{Name: "sales.create", Description: "Create sales quotations or orders"},
		{Name: "sales.update", Description: "Update sales details"},
		{Name: "sales.delete", Description: "Delete sales details"},

		// Finance Module
		{Name: "finance.view", Description: "View financial ledger and journal postings"},
		{Name: "finance.create", Description: "Create journal vouchers"},
		{Name: "finance.update", Description: "Update financial setups"},
		{Name: "finance.delete", Description: "Delete financial setups"},

		// Asset Module
		{Name: "asset.view", Description: "View corporate fixed assets"},
		{Name: "asset.create", Description: "Register fixed assets"},
		{Name: "asset.update", Description: "Modify fixed asset properties"},
		{Name: "asset.delete", Description: "Dispose fixed assets"},

		// Reports Module
		{Name: "report.view", Description: "Generate inventory, sales, purchasing, and finance reports"},

		// Settings Module
		{Name: "settings.view", Description: "View application configurations"},
		{Name: "settings.update", Description: "Update application configurations"},
	}

	permissionMap := make(map[string]uint64)
	for _, p := range permissionsList {
		var perm auth.Permission
		err := db.Where("name = ?", p.Name).First(&perm).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				p.UUID = helpers.GenerateUUID()
				if createErr := db.Create(&p).Error; createErr != nil {
					logger.Error("Failed to seed permission", zap.String("name", p.Name), zap.Error(createErr))
					return createErr
				}
				perm = p
			} else {
				return err
			}
		}
		permissionMap[perm.Name] = perm.ID
	}

	// 2. Seed Roles
	rolesList := []auth.Role{
		{Name: "superadmin", Description: "Administrator with absolute permissions bypass"},
		{Name: "admin", Description: "Administrator role"},
		{Name: "user", Description: "Standard user role"},
	}

	roleMap := make(map[string]uint64)
	for _, r := range rolesList {
		var role auth.Role
		err := db.Where("name = ?", r.Name).First(&role).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				r.UUID = helpers.GenerateUUID()
				if createErr := db.Create(&r).Error; createErr != nil {
					logger.Error("Failed to seed role", zap.String("name", r.Name), zap.Error(createErr))
					return createErr
				}
				role = r
			} else {
				return err
			}
		}
		roleMap[role.Name] = role.ID
	}

	// 3. Seed Role-Permissions (admin gets all, user gets view-only)
	rolePermsMap := map[string][]string{
		"admin": {
			"create_example", "read_example", "update_example",
			"company.view", "company.create", "company.update", "company.delete",
			"employee.view", "employee.create", "employee.update", "employee.delete",
			"master.view", "master.create", "master.update", "master.delete",
			"inventory.view", "inventory.create", "inventory.update", "inventory.delete",
			"purchase.view", "purchase.create", "purchase.update", "purchase.delete",
			"sales.view", "sales.create", "sales.update", "sales.delete",
			"finance.view", "finance.create", "finance.update", "finance.delete",
			"asset.view", "asset.create", "asset.update", "asset.delete",
			"report.view", "settings.view", "settings.update",
		},
		"user": {
			"read_example",
			"company.view",
			"employee.view",
			"master.view",
			"inventory.view",
			"purchase.view",
			"sales.view",
			"finance.view",
			"asset.view",
			"report.view",
		},
	}

	for roleName, perms := range rolePermsMap {
		roleID := roleMap[roleName]
		for _, permName := range perms {
			permID := permissionMap[permName]
			var rp auth.RolePermission
			err := db.Where("role_id = ? AND permission_id = ?", roleID, permID).First(&rp).Error
			if err != nil {
				if err == gorm.ErrRecordNotFound {
					rp.UUID = helpers.GenerateUUID()
					rp.RoleID = roleID
					rp.PermissionID = permID
					if createErr := db.Create(&rp).Error; createErr != nil {
						logger.Error("Failed to seed role-permission mapping", zap.Error(createErr))
						return createErr
					}
				} else {
					return err
				}
			}
		}
	}

	// 4. Seed Users
	usersList := []struct {
		Name     string
		Email    string
		Password string
		RoleName string
	}{
		{Name: "Super Admin", Email: "superadmin@example.com", Password: "password", RoleName: "superadmin"},
		{Name: "Admin", Email: "admin@example.com", Password: "password", RoleName: "admin"},
		{Name: "Standard User", Email: "user@example.com", Password: "password", RoleName: "user"},
	}

	for _, u := range usersList {
		var user auth.User
		err := db.Where("email = ?", u.Email).First(&user).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				hashedPassword, hashErr := helpers.HashPassword(u.Password)
				if hashErr != nil {
					return hashErr
				}
				user.Name = u.Name
				user.Email = u.Email
				user.Password = hashedPassword
				user.Status = "active"
				user.UUID = helpers.GenerateUUID()

				if createErr := db.Create(&user).Error; createErr != nil {
					logger.Error("Failed to seed user", zap.String("email", u.Email), zap.Error(createErr))
					return createErr
				}

				// Map user to role
				roleID := roleMap[u.RoleName]
				ur := auth.UserRole{
					UserID: user.ID,
					RoleID: roleID,
				}
				ur.UUID = helpers.GenerateUUID()
				if roleErr := db.Create(&ur).Error; roleErr != nil {
					logger.Error("Failed to assign role to user", zap.String("email", u.Email), zap.Error(roleErr))
					return roleErr
				}
			} else {
				return err
			}
		}
	}

	// 5. Seed Example Data
	examplesList := []example.Example{
		{Title: "Sample Document", Description: "This is a seeded sample document description", Status: "active"},
		{Title: "Archived Log", Description: "This is a seeded archived record description", Status: "inactive"},
	}

	for _, ex := range examplesList {
		var existing example.Example
		err := db.Where("title = ?", ex.Title).First(&existing).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				ex.UUID = helpers.GenerateUUID()
				var standardUser auth.User
				if userErr := db.Where("email = ?", "user@example.com").First(&standardUser).Error; userErr == nil {
					ex.CreatedBy = &standardUser.ID
				}

				if createErr := db.Create(&ex).Error; createErr != nil {
					logger.Error("Failed to seed example document", zap.Error(createErr))
					return createErr
				}
			} else {
				return err
			}
		}
	}

	// 6. Seed Company Profile
	var count int64
	db.Model(&company.Company{}).Count(&count)
	if count == 0 {
		c := company.Company{
			Name:    "Global Enterprise Corp",
			TaxID:   "12.345.678.9-012.000",
			Email:   "info@globalenterprise.com",
			Phone:   "+1 555-0199",
			Address: "100 corporate avenue, suite 500, New York, NY",
			Status:  "active",
		}
		c.UUID = helpers.GenerateUUID()
		if err := db.Create(&c).Error; err != nil {
			return err
		}

		// Seed main branch
		b := company.Branch{
			CompanyID: c.ID,
			Name:      "Headquarters",
			Code:      "HQ",
			Phone:     "+1 555-0199",
			Address:   "100 corporate avenue, suite 500, New York, NY",
			Status:    "active",
		}
		b.UUID = helpers.GenerateUUID()
		if err := db.Create(&b).Error; err != nil {
			return err
		}

		// Seed main warehouse
		wh := master.Warehouse{
			BranchID: b.ID,
			Name:     "Main Warehouse NY",
			Code:     "MW-NY",
			Address:  "100 corporate avenue, Warehouse Section, New York, NY",
			Status:   "active",
		}
		wh.UUID = helpers.GenerateUUID()
		if err := db.Create(&wh).Error; err != nil {
			return err
		}
	}

	// 7. Seed Currencies
	currencies := []master.Currency{
		{Name: "US Dollar", Code: "USD", Symbol: "$", ExchangeRate: 1.0, IsDefault: true},
		{Name: "Rupiah", Code: "IDR", Symbol: "Rp", ExchangeRate: 16000.0, IsDefault: false},
	}
	for _, curr := range currencies {
		var existing master.Currency
		if err := db.Where("code = ?", curr.Code).First(&existing).Error; err == gorm.ErrRecordNotFound {
			curr.UUID = helpers.GenerateUUID()
			if err := db.Create(&curr).Error; err != nil {
				return err
			}
		}
	}

	// 8. Seed Taxes
	taxes := []master.Tax{
		{Name: "VAT 11%", Code: "VAT11", Rate: 11.0},
		{Name: "Tax Exempt", Code: "EXEMPT", Rate: 0.0},
	}
	for _, tax := range taxes {
		var existing master.Tax
		if err := db.Where("code = ?", tax.Code).First(&existing).Error; err == gorm.ErrRecordNotFound {
			tax.UUID = helpers.GenerateUUID()
			if err := db.Create(&tax).Error; err != nil {
				return err
			}
		}
	}

	// 9. Seed Chart of Accounts
	coas := []finance.ChartOfAccount{
		{Code: "111000", Name: "Cash", Type: "asset", Status: "active", Balance: 1000000.0},
		{Code: "112000", Name: "Bank Accounts", Type: "asset", Status: "active", Balance: 5000000.0},
		{Code: "113000", Name: "Accounts Receivable", Type: "asset", Status: "active", Balance: 0.0},
		{Code: "114000", Name: "Inventory Assets", Type: "asset", Status: "active", Balance: 0.0},
		{Code: "120000", Name: "Fixed Assets", Type: "asset", Status: "active", Balance: 0.0},
		{Code: "211000", Name: "Accounts Payable", Type: "liability", Status: "active", Balance: 0.0},
		{Code: "311000", Name: "Common Stock", Type: "equity", Status: "active", Balance: 6000000.0},
		{Code: "320000", Name: "Retained Earnings", Type: "equity", Status: "active", Balance: 0.0},
		{Code: "411000", Name: "Sales Revenue", Type: "revenue", Status: "active", Balance: 0.0},
		{Code: "511000", Name: "Cost of Goods Sold", Type: "expense", Status: "active", Balance: 0.0},
		{Code: "512000", Name: "Depreciation Expense", Type: "expense", Status: "active", Balance: 0.0},
	}
	for _, coa := range coas {
		var existing finance.ChartOfAccount
		if err := db.Where("code = ?", coa.Code).First(&existing).Error; err == gorm.ErrRecordNotFound {
			coa.UUID = helpers.GenerateUUID()
			if err := db.Create(&coa).Error; err != nil {
				return err
			}
		}
	}

	// 10. Seed Numbering Sequences
	sequences := []settings.NumberingSequence{
		{Module: "sales_quotation", Prefix: "SQ", Format: "SQ/{YYYY}/{MM}/{SEQ}", NextSequence: 1},
		{Module: "sales_order", Prefix: "SO", Format: "SO/{YYYY}/{MM}/{SEQ}", NextSequence: 1},
		{Module: "delivery_order", Prefix: "DO", Format: "DO/{YYYY}/{MM}/{SEQ}", NextSequence: 1},
		{Module: "sales_invoice", Prefix: "SI", Format: "SI/{YYYY}/{MM}/{SEQ}", NextSequence: 1},
		{Module: "purchase_request", Prefix: "PR", Format: "PR/{YYYY}/{MM}/{SEQ}", NextSequence: 1},
		{Module: "purchase_order", Prefix: "PO", Format: "PO/{YYYY}/{MM}/{SEQ}", NextSequence: 1},
		{Module: "goods_receipt", Prefix: "GR", Format: "GR/{YYYY}/{MM}/{SEQ}", NextSequence: 1},
		{Module: "purchase_invoice", Prefix: "PI", Format: "PI/{YYYY}/{MM}/{SEQ}", NextSequence: 1},
		{Module: "journal", Prefix: "JV", Format: "JV/{YYYY}/{MM}/{SEQ}", NextSequence: 1},
		{Module: "stock_adjustment", Prefix: "SA", Format: "SA/{YYYY}/{MM}/{SEQ}", NextSequence: 1},
		{Module: "stock_transfer", Prefix: "ST", Format: "ST/{YYYY}/{MM}/{SEQ}", NextSequence: 1},
	}
	for _, seq := range sequences {
		var existing settings.NumberingSequence
		if err := db.Where("module = ?", seq.Module).First(&existing).Error; err == gorm.ErrRecordNotFound {
			seq.UUID = helpers.GenerateUUID()
			if err := db.Create(&seq).Error; err != nil {
				return err
			}
		}
	}

	logger.Info("Database seeding completed successfully.")
	return nil
}
