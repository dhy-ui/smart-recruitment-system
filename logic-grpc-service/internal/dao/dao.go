package dao

import (
	"logic-grpc-service/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Dao struct {
	db *gorm.DB
}

func NewDao(dsn string) (*Dao, error) {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	db.AutoMigrate(
		&model.User{},
		&model.CandidateProfile{},
		&model.Job{},
		&model.Application{},
		&model.ChatHistory{},
	)

	return &Dao{db: db}, nil
}

// ========== User DAO ==========

func (d *Dao) CreateUser(user *model.User) error {
	return d.db.Create(user).Error
}

func (d *Dao) GetUserByUsername(username string) (*model.User, error) {
	var user model.User
	err := d.db.Where("username = ?", username).First(&user).Error
	return &user, err
}

func (d *Dao) GetUserByID(id int64) (*model.User, error) {
	var user model.User
	err := d.db.First(&user, id).Error
	return &user, err
}

// ========== Profile DAO ==========

func (d *Dao) CreateProfile(profile *model.CandidateProfile) error {
	return d.db.Create(profile).Error
}

func (d *Dao) UpdateProfile(profile *model.CandidateProfile) error {
	return d.db.Where("user_id = ?", profile.UserID).Updates(profile).Error
}

func (d *Dao) GetProfileByUserID(userID int64) (*model.CandidateProfile, error) {
	var profile model.CandidateProfile
	err := d.db.Where("user_id = ?", userID).First(&profile).Error
	return &profile, err
}

func (d *Dao) UpdateResumeURL(userID int64, url string) error {
	return d.db.Model(&model.CandidateProfile{}).Where("user_id = ?", userID).Update("resume_url", url).Error
}

// ========== Job DAO ==========

func (d *Dao) CreateJob(job *model.Job) error {
	return d.db.Create(job).Error
}

func (d *Dao) UpdateJob(job *model.Job) error {
	return d.db.Save(job).Error
}

func (d *Dao) GetJobByID(id int64) (*model.Job, error) {
	var job model.Job
	err := d.db.First(&job, id).Error
	return &job, err
}

func (d *Dao) DeleteJob(id int64) error {
	return d.db.Delete(&model.Job{}, id).Error
}

func (d *Dao) ListJobs(page, pageSize int, keyword string) ([]model.Job, int64, error) {
	var jobs []model.Job
	var total int64
	query := d.db.Model(&model.Job{}).Where("status = ?", 1)
	if keyword != "" {
		query = query.Where("title LIKE ? OR description LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	query.Count(&total)
	err := query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&jobs).Error
	return jobs, total, err
}

func (d *Dao) ListJobsByHR(hrID int64, page, pageSize int) ([]model.Job, int64, error) {
	var jobs []model.Job
	var total int64
	query := d.db.Model(&model.Job{}).Where("hr_id = ?", hrID)
	query.Count(&total)
	err := query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&jobs).Error
	return jobs, total, err
}

// ========== Application DAO ==========

func (d *Dao) CreateApplication(app *model.Application) error {
	return d.db.Create(app).Error
}

func (d *Dao) GetApplication(jobID, candidateID int64) (*model.Application, error) {
	var app model.Application
	err := d.db.Where("job_id = ? AND candidate_id = ?", jobID, candidateID).First(&app).Error
	return &app, err
}

func (d *Dao) ListApplicationsByJob(jobID int64, page, pageSize int) ([]model.Application, int64, error) {
	var apps []model.Application
	var total int64
	query := d.db.Model(&model.Application{}).Where("job_id = ?", jobID)
	query.Count(&total)
	err := query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&apps).Error
	return apps, total, err
}

func (d *Dao) ListApplicationsByCandidate(candidateID int64, page, pageSize int) ([]model.Application, int64, error) {
	var apps []model.Application
	var total int64
	query := d.db.Model(&model.Application{}).Where("candidate_id = ?", candidateID)
	query.Count(&total)
	err := query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&apps).Error
	return apps, total, err
}

func (d *Dao) ListApplicationsForHR(hrID int64, page, pageSize int) ([]model.Application, int64, error) {
	var apps []model.Application
	var total int64
	query := d.db.Model(&model.Application{}).
		Joins("JOIN jobs ON jobs.id = applications.job_id").
		Where("jobs.hr_id = ?", hrID)
	query.Count(&total)
	err := query.Order("applications.created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&apps).Error
	return apps, total, err
}

// ========== Chat DAO ==========

func (d *Dao) SaveChatMessage(msg *model.ChatHistory) error {
	return d.db.Create(msg).Error
}

func (d *Dao) GetChatHistory(hrID int64) ([]model.ChatHistory, error) {
	var messages []model.ChatHistory
	err := d.db.Where("hr_id = ?", hrID).Order("created_at ASC").Find(&messages).Error
	return messages, err
}

// ========== AI Stats Queries ==========

func (d *Dao) GetTotalApplicationCount() (int64, error) {
	var count int64
	err := d.db.Model(&model.Application{}).Count(&count).Error
	return count, err
}

func (d *Dao) GetApplicationCountByJob(jobID int64) (int64, error) {
	var count int64
	err := d.db.Model(&model.Application{}).Where("job_id = ?", jobID).Count(&count).Error
	return count, err
}

func (d *Dao) GetJobApplicationStats() ([]map[string]interface{}, error) {
	type jobApplicationStat struct {
		JobID    int64  `gorm:"column:job_id"`
		JobTitle string `gorm:"column:job_title"`
		Count    int64  `gorm:"column:count"`
	}

	var rows []jobApplicationStat
	err := d.db.Model(&model.Job{}).
		Select("jobs.id as job_id, jobs.title as job_title, COUNT(applications.id) as count").
		Joins("LEFT JOIN applications ON applications.job_id = jobs.id").
		Where("jobs.status = ?", 1).
		Group("jobs.id, jobs.title").
		Order("count DESC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	results := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		results = append(results, map[string]interface{}{
			"job_id":    row.JobID,
			"job_title": row.JobTitle,
			"count":     row.Count,
		})
	}
	return results, nil
}

func (d *Dao) GetApplicationProfilesForAI() ([]map[string]interface{}, error) {
	type applicationProfile struct {
		ApplicationID int64  `gorm:"column:application_id"`
		JobID         int64  `gorm:"column:job_id"`
		JobTitle      string `gorm:"column:job_title"`
		CandidateID   int64  `gorm:"column:candidate_id"`
		Name          string `gorm:"column:name"`
		Phone         string `gorm:"column:phone"`
		Education     string `gorm:"column:education"`
		School        string `gorm:"column:school"`
		Experience    string `gorm:"column:experience"`
		Skills        string `gorm:"column:skills"`
		ResumeURL     string `gorm:"column:resume_url"`
		AppliedAt     string `gorm:"column:applied_at"`
	}

	var rows []applicationProfile
	err := d.db.Table("applications").
		Select(`applications.id as application_id,
			applications.job_id as job_id,
			jobs.title as job_title,
			applications.candidate_id as candidate_id,
			candidate_profiles.name as name,
			candidate_profiles.phone as phone,
			candidate_profiles.education as education,
			candidate_profiles.school as school,
			candidate_profiles.experience as experience,
			candidate_profiles.skills as skills,
			candidate_profiles.resume_url as resume_url,
			DATE_FORMAT(applications.created_at, '%Y-%m-%d %H:%i:%s') as applied_at`).
		Joins("JOIN jobs ON jobs.id = applications.job_id").
		Joins("JOIN candidate_profiles ON candidate_profiles.user_id = applications.candidate_id").
		Order("applications.created_at DESC").
		Limit(100).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	results := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		results = append(results, map[string]interface{}{
			"application_id": row.ApplicationID,
			"job_id":         row.JobID,
			"job_title":      row.JobTitle,
			"candidate_id":   row.CandidateID,
			"name":           row.Name,
			"phone":          row.Phone,
			"education":      row.Education,
			"school":         row.School,
			"experience":     row.Experience,
			"skills":         row.Skills,
			"resume_url":     row.ResumeURL,
			"applied_at":     row.AppliedAt,
		})
	}
	return results, nil
}

func (d *Dao) GetCandidatesBySkill(skill string) ([]model.CandidateProfile, error) {
	var profiles []model.CandidateProfile
	err := d.db.Where("skills LIKE ?", "%"+skill+"%").Find(&profiles).Error
	return profiles, err
}

func (d *Dao) GetCandidatesByEducation(education string) ([]model.CandidateProfile, error) {
	var profiles []model.CandidateProfile
	err := d.db.Where("education LIKE ?", "%"+education+"%").Find(&profiles).Error
	return profiles, err
}

func (d *Dao) GetAllJobsForAI() ([]model.Job, error) {
	var jobs []model.Job
	err := d.db.Where("status = ?", 1).Find(&jobs).Error
	return jobs, err
}

func (d *Dao) GetTotalCandidateCount() (int64, error) {
	var count int64
	err := d.db.Model(&model.User{}).Where("role = ?", 2).Count(&count).Error
	return count, err
}

func (d *Dao) GetTotalJobCount() (int64, error) {
	var count int64
	err := d.db.Model(&model.Job{}).Where("status = ?", 1).Count(&count).Error
	return count, err
}
