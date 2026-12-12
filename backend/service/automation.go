package service

import (
	"strings"
	"time"

	"goraven/backend/dependency"
	"goraven/backend/infra"
	"goraven/backend/po"
	"goraven/backend/repository"
	"goraven/backend/vo"
	"goraven/backend/vo/errs"
	"goraven/core/provider"
	"goraven/util"

	"github.com/8treenet/freedom"
)

func init() {
	freedom.Prepare(func(initiator freedom.Initiator) {
		initiator.BindService(func() *AutomationService {
			return &AutomationService{}
		})
		initiator.InjectController(func(ctx freedom.Context) (service *AutomationService) {
			initiator.FetchService(ctx, &service)
			return
		})
	})
}

// AutomationService 自动化任务服务
type AutomationService struct {
	Worker             freedom.Worker
	AutomationTaskRepo *repository.AutomationTaskRepository
	AutomationExecRepo *repository.AutomationExecutionRepository
	MsgSessionRepo     *repository.MsgSessionRepository
	ModelRepo          *repository.ProviderRepository
	PersonaRepo        *repository.PersonaRepository
	McpRepo            *repository.MCPRepository
	SkillRepo          *repository.SkillRepository
	TeamProjectRepo    *repository.TeamProjectRepository
}

// automationReasoningEffort 解析任务存档的思考强度：合法五档透传，
// 空值/非法值（功能上线前的历史任务）回退 high——即此前执行时写死的档位，后台执行不因脏数据失败
func automationReasoningEffort(stored string) provider.ReasoningEffort {
	s := strings.TrimSpace(stored)
	if s == "" {
		return provider.ReasoningEffortHigh
	}
	effort, err := provider.NormalizeReasoningEffort(s)
	if err != nil {
		return provider.ReasoningEffortHigh
	}
	return effort
}

// parseTaskReasoningEffort 校验运行配置修改传入的思考强度：仅接受五档小写取值，空值与非法值报错
func parseTaskReasoningEffort(input string) (provider.ReasoningEffort, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return "", errs.ErrAutomationTaskReasoningEffortInvalid
	}
	effort, err := provider.NormalizeReasoningEffort(s)
	if err != nil {
		return "", errs.ErrAutomationTaskReasoningEffortInvalid
	}
	return effort, nil
}

// newItem 任务 PO 转列表条目 VO（不含 requirement 与展示名称）
func newItem(task *po.AutomationTask) vo.AutomationTaskItem {
	return vo.AutomationTaskItem{
		Id:              task.Id,
		Title:           task.Title,
		UserId:          task.UserId,
		ExecType:        task.ExecType,
		RunAt:           task.RunAt,
		IntervalMinutes: task.IntervalMinutes,
		FixedTime:       task.FixedTime,
		Weekday:         task.Weekday,
		McpIds:          task.McpIds,
		SkillIds:        task.SkillIds,
		Project:         task.Project,
		SharedProjectId: task.SharedProjectId,
		AIModelId:       task.AIModelId,
		ReasoningEffort: string(automationReasoningEffort(task.ReasoningEffort)),
		PersonaId:       task.PersonaId,
		NextRunAt:       task.NextRunAt,
		Status:          task.Status,
		Deleted:         task.Deleted,
		Created:         task.Created,
		Updated:         task.Updated,
	}
}

// displayLookups 展示字段批量查询结果：各类 ID -> 可展示名称
type displayLookups struct {
	modelNames   map[int]string
	personaNames map[int]string
	projectNames map[int]string
	mcpNames     map[int]string
	skillNames   map[int]string
}

// loadDisplayLookups 汇总任务的各类关联 ID，批量 IN 查询构建名称映射
// 查询失败静默降级为空映射，不影响列表主体展示
func (service *AutomationService) loadDisplayLookups(userId string, tasks []po.AutomationTask) displayLookups {
	modelIds := make([]int, 0)
	personaIds := make([]int, 0)
	projectIds := make([]int, 0)
	mcpIds := make([]int, 0)
	skillIds := make([]int, 0)
	for i := range tasks {
		t := &tasks[i]
		if t.AIModelId > 0 {
			modelIds = append(modelIds, t.AIModelId)
		}
		if t.PersonaId > 0 {
			personaIds = append(personaIds, t.PersonaId)
		}
		if t.SharedProjectId > 0 {
			projectIds = append(projectIds, t.SharedProjectId)
		}
		mcpIds = append(mcpIds, parseJSONInts(t.McpIds)...)
		skillIds = append(skillIds, parseJSONInts(t.SkillIds)...)
	}
	modelIds = util.DedupInts(modelIds)
	personaIds = util.DedupInts(personaIds)
	projectIds = util.DedupInts(projectIds)
	mcpIds = util.DedupInts(mcpIds)
	skillIds = util.DedupInts(skillIds)

	lookups := displayLookups{
		modelNames:   map[int]string{},
		personaNames: map[int]string{},
		projectNames: map[int]string{},
		mcpNames:     map[int]string{},
		skillNames:   map[int]string{},
	}
	if len(modelIds) > 0 {
		if models, err := service.ModelRepo.GetModelsByIDs(modelIds); err == nil {
			for _, m := range models {
				lookups.modelNames[m.AIModelId] = m.DisplayName
			}
		}
	}
	if len(personaIds) > 0 {
		if personas, err := service.PersonaRepo.GetUserPersonasByIDs(personaIds); err == nil {
			for _, p := range personas {
				lookups.personaNames[p.PersonaId] = p.Name
			}
		}
	}
	if len(projectIds) > 0 {
		if projects, err := service.TeamProjectRepo.GetByIDs(projectIds); err == nil {
			for _, p := range projects {
				lookups.projectNames[p.Id] = p.ProjectName
			}
		}
	}
	if len(mcpIds) > 0 {
		if mcps, err := service.McpRepo.GetMCPEndpointsByIDs(mcpIds); err == nil {
			for _, m := range mcps {
				if m.DisplayName != "" {
					lookups.mcpNames[m.McpId] = m.DisplayName
				} else {
					lookups.mcpNames[m.McpId] = m.Name
				}
			}
		}
	}
	if len(skillIds) > 0 {
		if names, err := service.SkillRepo.GetUserSkillNameMapByIDs(userId, skillIds); err == nil {
			lookups.skillNames = names
		}
	}
	return lookups
}

// fillDisplayFields 依据名称映射填充条目的展示字段，缺失的引用留空
func fillDisplayFields(item *vo.AutomationTaskItem, lookups displayLookups) {
	item.AIModelName = lookups.modelNames[item.AIModelId]
	item.PersonaName = lookups.personaNames[item.PersonaId]
	item.SharedProjectName = lookups.projectNames[item.SharedProjectId]
	item.McpNames = make([]string, 0)
	for _, id := range parseJSONInts(item.McpIds) {
		if name, ok := lookups.mcpNames[id]; ok {
			item.McpNames = append(item.McpNames, name)
		}
	}
	item.SkillNames = make([]string, 0)
	for _, id := range parseJSONInts(item.SkillIds) {
		if name, ok := lookups.skillNames[id]; ok {
			item.SkillNames = append(item.SkillNames, name)
		}
	}
}

// ListTasks 分页查询当前用户的自动化任务列表（不含需求描述）
func (service *AutomationService) ListTasks(userId string, req *vo.AutomationTaskListReq) (*infra.PageResponse, error) {
	tasks, pr, err := service.AutomationTaskRepo.ListTasks(userId, req.Status, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}
	items := make([]vo.AutomationTaskItem, 0, len(tasks))
	for i := range tasks {
		items = append(items, newItem(&tasks[i]))
	}
	lookups := service.loadDisplayLookups(userId, tasks)
	for i := range items {
		fillDisplayFields(&items[i], lookups)
	}
	return &infra.PageResponse{
		List:       items,
		TotalPage:  pr.TotalPage,
		TotalCount: pr.TotalCount,
		Page:       pr.Page,
		PageSize:   pr.PageSize,
	}, nil
}

// GetTask 获取自动化任务详情（含需求描述）
func (service *AutomationService) GetTask(id int, userId string) (*vo.AutomationTaskDetail, error) {
	task, err := service.AutomationTaskRepo.GetTask(id, userId)
	if err != nil {
		return nil, errs.ErrAutomationTaskNotFound
	}
	item := newItem(task)
	fillDisplayFields(&item, service.loadDisplayLookups(userId, []po.AutomationTask{*task}))
	return &vo.AutomationTaskDetail{
		AutomationTaskItem: item,
		Requirement:        task.Requirement,
	}, nil
}

// ListExecutions 分页查询任务的执行记录（仅 id 与开始/完成时间）
func (service *AutomationService) ListExecutions(taskId int, userId string, req *vo.AutomationExecutionListReq) (*infra.PageResponse, error) {
	if _, err := service.AutomationTaskRepo.GetTask(taskId, userId); err != nil {
		return nil, errs.ErrAutomationTaskNotFound
	}
	records, pr, err := service.AutomationExecRepo.ListByTaskId(taskId, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}
	items := make([]vo.AutomationExecutionItem, 0, len(records))
	for _, r := range records {
		items = append(items, vo.AutomationExecutionItem{
			Id:         r.Id,
			StartedAt:  r.StartedAt,
			FinishedAt: r.FinishedAt,
		})
	}
	return &infra.PageResponse{
		List:       items,
		TotalPage:  pr.TotalPage,
		TotalCount: pr.TotalCount,
		Page:       pr.Page,
		PageSize:   pr.PageSize,
	}, nil
}

// GetExecutionAnswer 获取执行记录的回复内容（助手最终回复）
func (service *AutomationService) GetExecutionAnswer(taskId, executionId int, userId string) (*vo.AutomationAnswerRsp, error) {
	if _, err := service.AutomationTaskRepo.GetTask(taskId, userId); err != nil {
		return nil, errs.ErrAutomationTaskNotFound
	}
	execution, err := service.AutomationExecRepo.GetById(executionId)
	if err != nil || execution.AutomationTaskId != taskId {
		return nil, errs.ErrAutomationExecutionNotFound
	}

	messages, err := service.MsgSessionRepo.GetAllMessages(execution.SessionId)
	if err != nil {
		return nil, err
	}
	return &vo.AutomationAnswerRsp{Answer: extractAnswer(messages)}, nil
}

// DeleteTask 删除自动化任务（软删除）
func (service *AutomationService) DeleteTask(id int, userId string) error {
	if _, err := service.AutomationTaskRepo.GetTask(id, userId); err != nil {
		return errs.ErrAutomationTaskNotFound
	}
	return service.AutomationTaskRepo.SoftDelete(id, userId)
}

// UpdateTaskStatus 启用/停用自动化任务
// 停用保留 NextRunAt 原值（靠 status 过滤调度），启用时重算一次；重复设置幂等
func (service *AutomationService) UpdateTaskStatus(id int, userId string, req *vo.AutomationTaskStatusReq) error {
	if req.Status != po.AutomationStatusDisabled && req.Status != po.AutomationStatusEnabled {
		return errs.ErrAutomationTaskStatusInvalid
	}
	task, err := service.AutomationTaskRepo.GetTask(id, userId)
	if err != nil {
		return errs.ErrAutomationTaskNotFound
	}
	if task.Status == po.AutomationStatusDone {
		return errs.ErrAutomationTaskCompleted
	}
	if task.Status == req.Status {
		return nil
	}
	// 启用时校验角色模式引用的角色是否仍存在，已删除则拒绝启用并提示新建任务
	if req.Status == po.AutomationStatusEnabled && task.PersonaId > 0 {
		if _, err := service.PersonaRepo.GetUserPersonaByID(task.PersonaId, userId); err != nil {
			return errs.ErrAutomationTaskPersonaDeleted
		}
	}
	var next *time.Time
	if req.Status == po.AutomationStatusEnabled {
		nextRunAt, err := repository.CalcNextRunAt(task, time.Now())
		if err != nil {
			return err
		}
		next = &nextRunAt
	}
	return service.AutomationTaskRepo.UpdateStatus(id, userId, req.Status, next)
}

// UpdateTaskRequirement 修改任务需求描述，不改执行计划与 NextRunAt；
// 内容与原值相同视为幂等成功
func (service *AutomationService) UpdateTaskRequirement(id int, userId string, req *vo.AutomationTaskRequirementReq) error {
	if strings.TrimSpace(req.Requirement) == "" {
		return errs.ErrAutomationTaskRequirementEmpty
	}
	task, err := service.AutomationTaskRepo.GetTask(id, userId)
	if err != nil {
		return errs.ErrAutomationTaskNotFound
	}
	if task.Requirement == req.Requirement {
		return nil
	}
	task.Requirement = req.Requirement
	return service.AutomationTaskRepo.UpdateTask(task, false)
}

// validateTaskModelEditable 校验任务当前是否允许修改模型：
// 已选角色时模型由角色决定；已完成的任务不再修改
func validateTaskModelEditable(task *po.AutomationTask) error {
	if task.PersonaId > 0 {
		return errs.ErrAutomationTaskModelLocked
	}
	if task.Status == po.AutomationStatusDone {
		return errs.ErrAutomationTaskModelDone
	}
	return nil
}

// UpdateTaskModel 修改任务使用的模型，不重算 NextRunAt，仅影响之后的执行；
// 仅未选角色且未完成的任务可修改，模型需在用户可见的启用模型列表内（0 表示默认模型池）
func (service *AutomationService) UpdateTaskModel(id int, userId string, req *vo.AutomationTaskModelReq) error {
	task, err := service.AutomationTaskRepo.GetTask(id, userId)
	if err != nil {
		return errs.ErrAutomationTaskNotFound
	}
	if err := validateTaskModelEditable(task); err != nil {
		return err
	}
	if req.AIModelId > 0 {
		models, err := service.ModelRepo.FindEnabledModelsByUser(userId)
		if err != nil {
			return err
		}
		available := false
		for i := range models {
			if models[i].AIModelId == req.AIModelId {
				available = true
				break
			}
		}
		if !available {
			return errs.ErrAutomationTaskModelNotAvailable
		}
	}
	if task.AIModelId == req.AIModelId {
		return nil
	}
	return service.AutomationTaskRepo.UpdateAIModelId(id, userId, req.AIModelId)
}

// UpdateTaskReasoningEffort 修改任务执行的思考强度，不重算 NextRunAt，仅影响之后的执行；
// 思考强度不由角色决定，已选角色的任务同样可改，仅已完成任务不可改
func (service *AutomationService) UpdateTaskReasoningEffort(id int, userId string, req *vo.AutomationTaskReasoningReq) error {
	effort, err := parseTaskReasoningEffort(req.ReasoningEffort)
	if err != nil {
		return err
	}
	task, err := service.AutomationTaskRepo.GetTask(id, userId)
	if err != nil {
		return errs.ErrAutomationTaskNotFound
	}
	if task.Status == po.AutomationStatusDone {
		return errs.ErrAutomationTaskReasoningEffortDone
	}
	if automationReasoningEffort(task.ReasoningEffort) == effort {
		return nil
	}
	return service.AutomationTaskRepo.UpdateReasoningEffort(id, userId, string(effort))
}

// ExecuteTask 立即执行任务：复用调度器同一执行链路（静默后台执行、防重复推演、
// 成功后写执行记录）。任务执行中拒绝重复触发；单次任务执行后置为已完成。
func (service *AutomationService) ExecuteTask(id int, userId string, chat dependency.Chat) error {
	task, err := service.AutomationTaskRepo.GetTask(id, userId)
	if err != nil {
		return errs.ErrAutomationTaskNotFound
	}
	if task.Status == po.AutomationStatusDone {
		return errs.ErrAutomationTaskCompleted
	}
	// 执行中（调度触发或上次立即执行未结束）拒绝重复触发；
	// 锁查询失败不拦截，由 AutomationTask 内的 SetNX 兜底
	locked, lockErr := service.AutomationTaskRepo.IsTaskLocked(id)
	if lockErr == nil && locked {
		return errs.ErrAutomationTaskRunning
	}
	service.Worker.DeferRecycle()
	go func() {
		// 与调度器一致的触发语义：锁仲裁、单次置完成/周期占位推演、静默执行
		chat.AutomationTask(task, time.Now())
	}()
	return nil
}

// extractAnswer 从会话消息中提取助手最终回复（最后一条助手消息）
// 自动化任务不支持连续对话，会话内仅一轮用户交互，输入始终为任务需求
func extractAnswer(messages []po.Message) string {
	var answer string
	for _, m := range messages {
		if m.RoleType == po.RoleTypeAssistant {
			answer = m.Content
		}
	}
	return answer
}
