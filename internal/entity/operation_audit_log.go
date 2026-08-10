package entity

import "time"

type OperationAuditLogDO struct {
	ID        int64     `gorm:"column:id;primaryKey"`
	Action    string    `gorm:"column:action"`
	Actor     string    `gorm:"column:actor"`
	Detail    string    `gorm:"column:detail"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (OperationAuditLogDO) TableName() string {
	return "operation_audit_log"
}
