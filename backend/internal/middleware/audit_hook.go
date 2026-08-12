package middleware

import (
	"encoding/json"
	"fmt"
	"strings"

	"go-boilerplate/internal/modules/audit/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AuditHookPlugin registers GORM callbacks for automatic audit logging
type AuditHookPlugin struct {
	db *gorm.DB
}

func NewAuditHookPlugin(db *gorm.DB) *AuditHookPlugin {
	return &AuditHookPlugin{db: db}
}

func (p *AuditHookPlugin) Name() string {
	return "audit_hook"
}

func (p *AuditHookPlugin) Initialize(db *gorm.DB) error {
	// Register after-create callback
	db.Callback().Create().After("gorm:create").Register("audit:after_create", p.afterCreate)
	// Register before-update callback (capture old data)
	db.Callback().Update().Before("gorm:update").Register("audit:before_update", p.beforeUpdate)
	// Register after-update callback
	db.Callback().Update().After("gorm:update").Register("audit:after_update", p.afterUpdate)
	// Register after-delete callback
	db.Callback().Delete().After("gorm:delete").Register("audit:after_delete", p.afterDelete)
	return nil
}

// skipAuditTable returns true for tables that should not be audited to prevent infinite recursion
func skipAuditTable(tableName string) bool {
	skip := []string{"audit_logs", "numbering_sequences", "stock_movements"}
	for _, t := range skip {
		if strings.EqualFold(tableName, t) {
			return true
		}
	}
	return false
}

func getTableName(stmt *gorm.Statement) string {
	if stmt == nil {
		return ""
	}
	return stmt.Table
}

func getRecordUUID(stmt *gorm.Statement) string {
	if stmt == nil || stmt.ReflectValue.IsZero() {
		return ""
	}
	// Try to get UUID field from the model
	rv := stmt.ReflectValue
	if rv.Kind() == 0 {
		return ""
	}

	// Access via map representation
	if m, ok := stmt.Dest.(map[string]interface{}); ok {
		if u, ok := m["uuid"]; ok {
			return fmt.Sprintf("%v", u)
		}
	}

	// Try to get via field
	field := rv.FieldByName("UUID")
	if field.IsValid() {
		return fmt.Sprintf("%v", field.Interface())
	}
	return ""
}

func toJSON(v interface{}) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}

func (p *AuditHookPlugin) writeLog(action, module, recordUUID, oldData, newData string) {
	log := &entity.AuditLog{
		UUID:       uuid.New().String(),
		Action:     action,
		Module:     module,
		RecordUUID: recordUUID,
		OldData:    oldData,
		NewData:    newData,
	}
	// Use a separate DB session to avoid recursive callbacks
	p.db.Session(&gorm.Session{SkipHooks: true}).Create(log)
}

func (p *AuditHookPlugin) afterCreate(db *gorm.DB) {
	if db.Statement == nil || db.Error != nil {
		return
	}
	tableName := getTableName(db.Statement)
	if skipAuditTable(tableName) {
		return
	}

	recordUUID := getRecordUUID(db.Statement)
	newData := toJSON(db.Statement.Dest)
	p.writeLog("create", tableName, recordUUID, "", newData)
}

func (p *AuditHookPlugin) beforeUpdate(db *gorm.DB) {
	if db.Statement == nil {
		return
	}
	tableName := getTableName(db.Statement)
	if skipAuditTable(tableName) {
		return
	}
	// Store old data in statement context for use in afterUpdate
	var oldData map[string]interface{}
	if db.Statement.ReflectValue.IsValid() {
		b, _ := json.Marshal(db.Statement.Dest)
		json.Unmarshal(b, &oldData)
	}
	db.Statement.Set("audit_old_data", toJSON(oldData))
}

func (p *AuditHookPlugin) afterUpdate(db *gorm.DB) {
	if db.Statement == nil || db.Error != nil {
		return
	}
	tableName := getTableName(db.Statement)
	if skipAuditTable(tableName) {
		return
	}

	oldData, _ := db.Statement.Get("audit_old_data")
	recordUUID := getRecordUUID(db.Statement)
	newData := toJSON(db.Statement.Dest)
	p.writeLog("update", tableName, recordUUID, fmt.Sprintf("%v", oldData), newData)
}

func (p *AuditHookPlugin) afterDelete(db *gorm.DB) {
	if db.Statement == nil || db.Error != nil {
		return
	}
	tableName := getTableName(db.Statement)
	if skipAuditTable(tableName) {
		return
	}

	recordUUID := getRecordUUID(db.Statement)
	oldData := toJSON(db.Statement.Dest)
	p.writeLog("delete", tableName, recordUUID, oldData, "")
}
