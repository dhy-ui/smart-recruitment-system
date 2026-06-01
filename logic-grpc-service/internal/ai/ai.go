package ai

import (
	"context"
	"fmt"
	"strings"
	"time"

	"logic-grpc-service/internal/dao"

	"github.com/cloudwego/eino-ext/components/model/ark"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

type AIService struct {
	chatModel model.ChatModel
	dao       *dao.Dao
}

func NewAIService(apiKey, modelName, baseURL string, dao *dao.Dao) (*AIService, error) {
	chatModel, err := ark.NewChatModel(context.Background(), &ark.ChatModelConfig{
		APIKey:  apiKey,
		Model:   modelName,
		BaseURL: baseURL,
		Timeout: durationPtr(10 * time.Minute),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create ark chat model: %w", err)
	}

	return &AIService{
		chatModel: chatModel,
		dao:       dao,
	}, nil
}

func (s *AIService) Chat(ctx context.Context, hrID int64, userMessage string) (string, error) {
	businessContext, err := s.buildBusinessContext(userMessage)
	if err != nil {
		return "", fmt.Errorf("failed to build business context: %w", err)
	}

	systemPrompt := s.buildSystemPrompt(businessContext)
	messages := []*schema.Message{
		schema.SystemMessage(systemPrompt),
		schema.UserMessage(userMessage),
	}

	resp, err := s.chatModel.Generate(ctx, messages)
	if err != nil {
		return "", fmt.Errorf("failed to generate response: %w", err)
	}

	return resp.Content, nil
}

func (s *AIService) buildSystemPrompt(businessContext string) string {
	return fmt.Sprintf(`你是一个智能招聘系统的AI助手，专门帮助HR进行招聘数据分析和查询。

你可以回答以下类型的问题：
1. 投递总人数统计
2. 单个岗位的投递统计
3. 符合特定条件的候选人筛选（如技能、学历等）
4. 岗位热度数据分析
5. 候选人信息查询

当前系统数据概况：
%s

请根据以上数据回答HR的问题。回答要简洁、专业、有数据支撑。
如果问题与招聘数据无关，请礼貌地引导用户询问招聘相关问题。`, businessContext)
}

func (s *AIService) buildBusinessContext(userMessage string) (string, error) {
	var contextParts []string

	totalApps, err := s.dao.GetTotalApplicationCount()
	if err == nil {
		contextParts = append(contextParts, fmt.Sprintf("- 总投递数：%d 份", totalApps))
	}

	totalCandidates, err := s.dao.GetTotalCandidateCount()
	if err == nil {
		contextParts = append(contextParts, fmt.Sprintf("- 注册候选人数：%d 人", totalCandidates))
	}

	totalJobs, err := s.dao.GetTotalJobCount()
	if err == nil {
		contextParts = append(contextParts, fmt.Sprintf("- 在招岗位数：%d 个", totalJobs))
	}

	jobStats, err := s.dao.GetJobApplicationStats()
	if err == nil && len(jobStats) > 0 {
		contextParts = append(contextParts, "\n各岗位投递情况：")
		for _, stat := range jobStats {
			title := fmt.Sprint(stat["job_title"])
			count := toInt64(stat["count"])
			contextParts = append(contextParts, fmt.Sprintf("  - %s: %d 份投递", title, count))
		}
	}

	applicationProfiles, err := s.dao.GetApplicationProfilesForAI()
	if err == nil && len(applicationProfiles) > 0 {
		contextParts = append(contextParts, "\n最近投递候选人档案明细：")
		for _, item := range applicationProfiles {
			contextParts = append(contextParts, fmt.Sprintf(
				"  - 投递ID:%v，岗位:%s，候选人:%s，电话:%s，学历:%s，学校:%s，技能:%s，项目/经历:%s，简历:%s，投递时间:%s",
				item["application_id"],
				fmt.Sprint(item["job_title"]),
				fmt.Sprint(item["name"]),
				fmt.Sprint(item["phone"]),
				fmt.Sprint(item["education"]),
				fmt.Sprint(item["school"]),
				fmt.Sprint(item["skills"]),
				shortText(fmt.Sprint(item["experience"]), 80),
				resumeStatus(fmt.Sprint(item["resume_url"])),
				fmt.Sprint(item["applied_at"]),
			))
		}
	}

	lowerMsg := strings.ToLower(userMessage)
	if strings.Contains(lowerMsg, "技能") || strings.Contains(lowerMsg, "skill") {
		skills := extractSkillKeywords(userMessage)
		for _, skill := range skills {
			candidates, err := s.dao.GetCandidatesBySkill(skill)
			if err == nil && len(candidates) > 0 {
				contextParts = append(contextParts, fmt.Sprintf("\n具备 %s 技能的候选人：", skill))
				for _, c := range candidates {
					contextParts = append(contextParts, fmt.Sprintf("  - %s (%s, %s)", c.Name, c.Education, c.School))
				}
			}
		}
	}

	if strings.Contains(lowerMsg, "学历") || strings.Contains(lowerMsg, "本科") ||
		strings.Contains(lowerMsg, "硕士") || strings.Contains(lowerMsg, "博士") {
		educations := []string{"本科", "硕士", "博士"}
		for _, edu := range educations {
			if strings.Contains(lowerMsg, edu) {
				candidates, err := s.dao.GetCandidatesByEducation(edu)
				if err == nil && len(candidates) > 0 {
					contextParts = append(contextParts, fmt.Sprintf("\n%s学历候选人：%d 人", edu, len(candidates)))
				}
			}
		}
	}

	jobs, err := s.dao.GetAllJobsForAI()
	if err == nil && len(jobs) > 0 {
		contextParts = append(contextParts, "\n当前在招岗位列表：")
		for _, job := range jobs {
			contextParts = append(contextParts, fmt.Sprintf("  - [ID:%d] %s (%s)", job.ID, job.Title, job.Location))
		}
	}

	return strings.Join(contextParts, "\n"), nil
}

func durationPtr(d time.Duration) *time.Duration {
	return &d
}

func toInt64(value interface{}) int64 {
	switch v := value.(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case int32:
		return int64(v)
	case uint64:
		return int64(v)
	case float64:
		return int64(v)
	case []byte:
		var n int64
		_, _ = fmt.Sscanf(string(v), "%d", &n)
		return n
	case string:
		var n int64
		_, _ = fmt.Sscanf(v, "%d", &n)
		return n
	default:
		return 0
	}
}

func shortText(text string, maxLen int) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return "未填写"
	}
	runes := []rune(text)
	if len(runes) <= maxLen {
		return text
	}
	return string(runes[:maxLen]) + "..."
}

func resumeStatus(fileKey string) string {
	if strings.TrimSpace(fileKey) == "" {
		return "未上传"
	}
	return "已上传"
}

func extractSkillKeywords(message string) []string {
	commonSkills := []string{
		"Go", "Golang", "Java", "Python", "JavaScript", "TypeScript",
		"React", "Vue", "Angular", "Node.js", "Spring",
		"MySQL", "Redis", "MongoDB", "PostgreSQL",
		"Docker", "Kubernetes", "K8s", "AWS", "Linux",
		"gRPC", "微服务", "分布式",
	}

	var found []string
	lowerMsg := strings.ToLower(message)
	for _, skill := range commonSkills {
		if strings.Contains(lowerMsg, strings.ToLower(skill)) {
			found = append(found, skill)
		}
	}
	return found
}
