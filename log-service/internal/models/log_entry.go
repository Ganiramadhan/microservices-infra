package models

import (
	"time"

	"gorm.io/gorm"
)

type LogEntry struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	ServiceName  string         `gorm:"type:varchar(100);index" json:"service_name"`
	Endpoint     string         `gorm:"type:varchar(500);index" json:"endpoint"`
	Method       string         `gorm:"type:varchar(10)" json:"method"`
	RequestID    string         `gorm:"type:varchar(100);index" json:"request_id"`
	UserID       string         `gorm:"type:varchar(100);index" json:"user_id"`
	IPAddress    string         `gorm:"type:varchar(50)" json:"ip_address"`
	UserAgent    string         `gorm:"type:varchar(500)" json:"user_agent"`
	RequestBody  string         `gorm:"type:text" json:"request_body"`
	ResponseBody string         `gorm:"type:text" json:"response_body"`
	StatusCode   int            `gorm:"index" json:"status_code"`
	DurationMs   int64          `json:"duration_ms"`
	ErrorMessage string         `gorm:"type:text" json:"error_message"`
	LogLevel     string         `gorm:"type:varchar(20);index" json:"log_level"`
	Metadata     string         `gorm:"type:jsonb" json:"metadata"`
	Timestamp    time.Time      `gorm:"index" json:"timestamp"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (LogEntry) TableName() string {
	return "log_entries"
}

type LogFilter struct {
	ServiceName string
	Endpoint    string
	RequestID   string
	UserID      string
	LogLevel    string
	StatusCode  int
	StartTime   time.Time
	EndTime     time.Time
	Page        int
	PageSize    int
}

type LogStats struct {
	ServiceName string    `json:"service_name"`
	TotalLogs   int64     `json:"total_logs"`
	ErrorCount  int64     `json:"error_count"`
	AvgDuration float64   `json:"avg_duration_ms"`
	LastLogTime time.Time `json:"last_log_time"`
}
