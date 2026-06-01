package model

import "time"

type User struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Username  string    `gorm:"type:varchar(50);uniqueIndex;not null" json:"username"`
	Password  string    `gorm:"type:varchar(255);not null" json:"-"`
	Role      int32     `gorm:"type:tinyint;not null;comment:'1=HR, 2=候选人'" json:"role"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type CandidateProfile struct {
	ID         int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     int64     `gorm:"uniqueIndex;not null" json:"user_id"`
	Name       string    `gorm:"type:varchar(50);not null" json:"name"`
	Phone      string    `gorm:"type:varchar(20);not null" json:"phone"`
	Education  string    `gorm:"type:varchar(50);not null" json:"education"`
	School     string    `gorm:"type:varchar(100);not null" json:"school"`
	Experience string    `gorm:"type:text;not null" json:"experience"`
	Skills     string    `gorm:"type:varchar(500);not null" json:"skills"`
	ResumeURL  string    `gorm:"type:varchar(500);default:''" json:"resume_url"`
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type Job struct {
	ID           int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	HrID         int64     `gorm:"not null;index" json:"hr_id"`
	Title        string    `gorm:"type:varchar(100);not null" json:"title"`
	Description  string    `gorm:"type:text;not null" json:"description"`
	Requirements string    `gorm:"type:text;not null" json:"requirements"`
	Salary       string    `gorm:"type:varchar(50);default:''" json:"salary"`
	Location     string    `gorm:"type:varchar(100);default:''" json:"location"`
	Status       int32     `gorm:"type:tinyint;not null;default:1;comment:'1=上架, 2=下架'" json:"status"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type Application struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	JobID       int64     `gorm:"not null;index:idx_job_candidate,priority:1" json:"job_id"`
	CandidateID int64     `gorm:"not null;index:idx_job_candidate,priority:2" json:"candidate_id"`
	Status      int32     `gorm:"type:tinyint;not null;default:1;comment:'1=已投递, 2=已查看, 3=通过, 4=拒绝'" json:"status"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type ChatHistory struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	HrID      int64     `gorm:"not null;index" json:"hr_id"`
	Role      string    `gorm:"type:varchar(20);not null;comment:'user/assistant'" json:"role"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}
