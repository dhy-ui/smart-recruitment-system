package pb

import "encoding/json"

func JSONMarshal(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}

func JSONUnmarshal(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Role     int32  `json:"role"`
}

type RegisterResponse struct {
	UserId  int64  `json:"user_id"`
	Message string `json:"message"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	UserId   int64  `json:"user_id"`
	Username string `json:"username"`
	Role     int32  `json:"role"`
	Token    string `json:"token"`
}

type GetUserInfoRequest struct {
	UserId int64 `json:"user_id"`
}

type GetUserInfoResponse struct {
	UserId   int64  `json:"user_id"`
	Username string `json:"username"`
	Role     int32  `json:"role"`
}

type CreateJobRequest struct {
	HrId         int64  `json:"hr_id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	Requirements string `json:"requirements"`
	Salary       string `json:"salary"`
	Location     string `json:"location"`
}

type CreateJobResponse struct {
	JobId   int64  `json:"job_id"`
	Message string `json:"message"`
}

type UpdateJobRequest struct {
	JobId        int64  `json:"job_id"`
	HrId         int64  `json:"hr_id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	Requirements string `json:"requirements"`
	Salary       string `json:"salary"`
	Location     string `json:"location"`
	Status       int32  `json:"status"`
}

type UpdateJobResponse struct {
	Message string `json:"message"`
}

type DeleteJobRequest struct {
	JobId int64 `json:"job_id"`
	HrId  int64 `json:"hr_id"`
}

type DeleteJobResponse struct {
	Message string `json:"message"`
}

type GetJobRequest struct {
	JobId int64 `json:"job_id"`
}

type GetJobResponse struct {
	Id           int64  `json:"id"`
	HrId         int64  `json:"hr_id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	Requirements string `json:"requirements"`
	Salary       string `json:"salary"`
	Location     string `json:"location"`
	Status       int32  `json:"status"`
	CreatedAt    string `json:"created_at"`
}

type ListJobsRequest struct {
	Page     int32  `json:"page"`
	PageSize int32  `json:"page_size"`
	Keyword  string `json:"keyword"`
}

type ListHRJobsRequest struct {
	HrId     int64 `json:"hr_id"`
	Page     int32 `json:"page"`
	PageSize int32 `json:"page_size"`
}

type ListJobsResponse struct {
	Jobs  []*GetJobResponse `json:"jobs"`
	Total int64             `json:"total"`
}

type CreateProfileRequest struct {
	UserId     int64  `json:"user_id"`
	Name       string `json:"name"`
	Phone      string `json:"phone"`
	Education  string `json:"education"`
	School     string `json:"school"`
	Experience string `json:"experience"`
	Skills     string `json:"skills"`
}

type CreateProfileResponse struct {
	ProfileId int64  `json:"profile_id"`
	Message   string `json:"message"`
}

type UpdateProfileRequest struct {
	UserId     int64  `json:"user_id"`
	Name       string `json:"name"`
	Phone      string `json:"phone"`
	Education  string `json:"education"`
	School     string `json:"school"`
	Experience string `json:"experience"`
	Skills     string `json:"skills"`
}

type UpdateProfileResponse struct {
	Message string `json:"message"`
}

type GetProfileRequest struct {
	UserId int64 `json:"user_id"`
}

type GetProfileResponse struct {
	Id         int64  `json:"id"`
	UserId     int64  `json:"user_id"`
	Name       string `json:"name"`
	Phone      string `json:"phone"`
	Education  string `json:"education"`
	School     string `json:"school"`
	Experience string `json:"experience"`
	Skills     string `json:"skills"`
	ResumeUrl  string `json:"resume_url"`
}

type ApplyRequest struct {
	JobId       int64 `json:"job_id"`
	CandidateId int64 `json:"candidate_id"`
}

type ApplyResponse struct {
	ApplicationId int64  `json:"application_id"`
	Message       string `json:"message"`
}

type ListAppsByJobRequest struct {
	JobId    int64 `json:"job_id"`
	HrId     int64 `json:"hr_id"`
	Page     int32 `json:"page"`
	PageSize int32 `json:"page_size"`
}

type ListAppsByCandidateRequest struct {
	CandidateId int64 `json:"candidate_id"`
	Page        int32 `json:"page"`
	PageSize    int32 `json:"page_size"`
}

type ListAllAppsForHRRequest struct {
	HrId     int64 `json:"hr_id"`
	Page     int32 `json:"page"`
	PageSize int32 `json:"page_size"`
}

type ListAppsResponse struct {
	Applications []*ApplicationInfo `json:"applications"`
	Total        int64              `json:"total"`
}

type ApplicationInfo struct {
	Id                 int64  `json:"id"`
	JobId              int64  `json:"job_id"`
	JobTitle           string `json:"job_title"`
	CandidateId        int64  `json:"candidate_id"`
	CandidateName      string `json:"candidate_name"`
	CandidatePhone     string `json:"candidate_phone"`
	CandidateEducation string `json:"candidate_education"`
	CandidateSchool    string `json:"candidate_school"`
	CandidateSkills    string `json:"candidate_skills"`
	ResumeUrl          string `json:"resume_url"`
	Status             int32  `json:"status"`
	CreatedAt          string `json:"created_at"`
}

type GetUploadURLRequest struct {
	UserId   int64  `json:"user_id"`
	Filename string `json:"filename"`
}

type GetUploadURLResponse struct {
	UploadUrl string `json:"upload_url"`
	FileKey   string `json:"file_key"`
}

type GetDownloadURLRequest struct {
	FileKey string `json:"file_key"`
}

type GetDownloadURLResponse struct {
	DownloadUrl string `json:"download_url"`
}

type SendMessageRequest struct {
	HrId    int64  `json:"hr_id"`
	Message string `json:"message"`
}

type SendMessageResponse struct {
	Reply string `json:"reply"`
}

type GetChatHistoryRequest struct {
	HrId int64 `json:"hr_id"`
}

type GetChatHistoryResponse struct {
	Messages []*ChatMessage `json:"messages"`
}

type ChatMessage struct {
	Id        int64  `json:"id"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}
