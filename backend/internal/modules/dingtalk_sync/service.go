package dingtalk_sync

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"sat-telemetry-eval/backend/internal/modules/user"
	"sat-telemetry-eval/backend/internal/platform/log"
)

// Service 同步业务逻辑层接口
type Service interface {
	SyncDepartments(ctx *gin.Context) (*SyncLog, error)
	SyncUsers(ctx *gin.Context) (*SyncLog, error)
	SyncAll(ctx *gin.Context) (*SyncLog, error)
	DeactivateInactiveUsers(ctx *gin.Context) (int, error)
	GetSyncStatus(ctx *gin.Context) (*SyncStatusResponse, error)
	GetSyncLogs(ctx *gin.Context, req *SyncLogListRequest) (*SyncLogListResponse, error)
	ListDepartments(ctx *gin.Context) ([]*Department, error)
	GetUserDepartments(ctx *gin.Context, userID int64) ([]*Department, error)
}

type service struct {
	repo     Repository
	client   *DingTalkClient
	userRepo user.Repository
}

// NewService 创建同步业务逻辑层
func NewService(repo Repository, userRepo user.Repository) Service {
	return &service{
		repo:     repo,
		client:   NewDingTalkClient(),
		userRepo: userRepo,
	}
}

// SyncDepartments 同步部门
func (s *service) SyncDepartments(ctx *gin.Context) (*SyncLog, error) {
	log.Info("[SyncService] 开始同步部门")

	// 创建同步日志
	syncLog := &SyncLog{
		SyncType: "department",
		Status:   "running",
		StartAt:  time.Now().Unix(),
	}
	logID, err := s.repo.CreateSyncLog(ctx, syncLog)
	if err != nil {
		return nil, fmt.Errorf("创建同步日志失败: %w", err)
	}
	syncLog.ID = logID

	// 获取钉钉部门列表
	dingDepts, err := s.client.GetDepartmentList()
	if err != nil {
		syncLog.Status = "failed"
		syncLog.ErrorMessage = err.Error()
		endAt := time.Now().Unix()
		syncLog.EndAt = &endAt
		s.repo.UpdateSyncLog(ctx, syncLog)
		return syncLog, fmt.Errorf("获取钉钉部门列表失败: %w", err)
	}

	syncLog.TotalDepartments = len(dingDepts)
	syncedDingIDs := []int64{}

	// 同步部门
	for _, dingDept := range dingDepts {
		// 查找系统中是否已存在该部门
		existingDept, err := s.repo.GetDepartmentByDingID(ctx, dingDept.DeptID)
		if err != nil {
			log.Error("[SyncService] 查询部门失败: dingDeptID=%d, err=%v", dingDept.DeptID, err)
			syncLog.FailedDepartments++
			continue
		}

		if existingDept == nil {
			// 新增部门
			newDept := &Department{
				DingDeptID:       dingDept.DeptID,
				Name:             dingDept.Name,
				ParentDingDeptID: dingDept.ParentID,
				Level:            1, // 默认层级，后续根据父级计算
				OrderNum:         parseOrder(dingDept.Order),
				Status:           1,
			}

			// 查找父级部门获取系统内部ID和层级
			// 根部门（parent_id == 1 或 parent_id == dept_id）的 parent_id 设为 null
			if dingDept.ParentID > 0 && dingDept.ParentID != dingDept.DeptID {
				parentDept, _ := s.repo.GetDepartmentByDingID(ctx, dingDept.ParentID)
				if parentDept != nil {
					parentID := parentDept.ID
					newDept.ParentID = &parentID
					newDept.Level = parentDept.Level + 1
				}
			}

			if _, err := s.repo.CreateDepartment(ctx, newDept); err != nil {
				log.Error("[SyncService] 创建部门失败: name=%s, err=%v", dingDept.Name, err)
				syncLog.FailedDepartments++
				continue
			}
			syncLog.SyncedDepartments++
		} else {
			// 更新部门
			existingDept.Name = dingDept.Name
			existingDept.ParentDingDeptID = dingDept.ParentID
			existingDept.OrderNum = parseOrder(dingDept.Order)
			existingDept.Status = 1

			// 更新父级关联
			// 根部门（parent_id == 1 或 parent_id == dept_id）的 parent_id 设为 null
			if dingDept.ParentID > 0 && dingDept.ParentID != dingDept.DeptID {
				parentDept, _ := s.repo.GetDepartmentByDingID(ctx, dingDept.ParentID)
				if parentDept != nil {
					parentID := parentDept.ID
					existingDept.ParentID = &parentID
					existingDept.Level = parentDept.Level + 1
				}
			} else {
				existingDept.ParentID = nil
				existingDept.Level = 1
			}

			if err := s.repo.UpdateDepartment(ctx, existingDept); err != nil {
				log.Error("[SyncService] 更新部门失败: dingDeptID=%d, err=%v", dingDept.DeptID, err)
				syncLog.FailedDepartments++
				continue
			}
			syncLog.SyncedDepartments++
		}

		syncedDingIDs = append(syncedDingIDs, dingDept.DeptID)
	}

	// 停用不在钉钉中的部门
	if len(syncedDingIDs) > 0 {
		deactivated, _ := s.repo.DeactivateDepartments(ctx, syncedDingIDs)
		log.Info("[SyncService] 停用部门数量: %d", deactivated)
	}

	// 更新同步日志
	syncLog.Status = "success"
	endAt := time.Now().Unix()
	syncLog.EndAt = &endAt
	if err := s.repo.UpdateSyncLog(ctx, syncLog); err != nil {
		log.Error("[SyncService] 更新同步日志失败: %v", err)
	}

	log.Info("[SyncService] 部门同步完成: total=%d, synced=%d, failed=%d",
		syncLog.TotalDepartments, syncLog.SyncedDepartments, syncLog.FailedDepartments)

	return syncLog, nil
}

// SyncUsers 同步用户
func (s *service) SyncUsers(ctx *gin.Context) (*SyncLog, error) {
	log.Info("[SyncService] 开始同步用户")

	// 创建同步日志
	syncLog := &SyncLog{
		SyncType: "user",
		Status:   "running",
		StartAt:  time.Now().Unix(),
	}
	logID, err := s.repo.CreateSyncLog(ctx, syncLog)
	if err != nil {
		return nil, fmt.Errorf("创建同步日志失败: %w", err)
	}
	syncLog.ID = logID

	// 获取所有部门
	departments, err := s.repo.ListDepartments(ctx)
	if err != nil {
		syncLog.Status = "failed"
		syncLog.ErrorMessage = err.Error()
		endAt := time.Now().Unix()
		syncLog.EndAt = &endAt
		s.repo.UpdateSyncLog(ctx, syncLog)
		return syncLog, fmt.Errorf("获取部门列表失败: %w", err)
	}

	syncLog.TotalDepartments = len(departments)
	processedUsers := map[string]bool{} // 去重

	// 遍历部门获取用户
	for _, dept := range departments {
		if dept.Status != 1 {
			continue
		}

		// 获取部门下的用户列表
		dingUsers, err := s.client.GetDepartmentUserList(dept.DingDeptID)
		if err != nil {
			log.Error("[SyncService] 获取部门用户列表失败: deptID=%d, err=%v", dept.DingDeptID, err)
			syncLog.FailedDepartments++
			continue
		}
		syncLog.SyncedDepartments++

		// 同步每个用户
		for _, dingUser := range dingUsers {
			if processedUsers[dingUser.UserID] {
				continue
			}
			processedUsers[dingUser.UserID] = true
			syncLog.TotalUsers++

			// 获取用户详情
			userDetail, err := s.client.GetUserDetail(dingUser.UserID)
			if err != nil {
				log.Error("[SyncService] 获取用户详情失败: userID=%s, err=%v", dingUser.UserID, err)
				syncLog.FailedUsers++
				continue
			}

			// 根据手机号查找系统用户
			if userDetail.Mobile == "" {
				log.Warn("[SyncService] 用户没有手机号: userID=%s, name=%s", dingUser.UserID, dingUser.Name)
				syncLog.FailedUsers++
				continue
			}

			sysUser, err := s.userRepo.GetByPhone(ctx, userDetail.Mobile)
			if err != nil {
				log.Error("[SyncService] 查询系统用户失败: phone=%s, err=%v", userDetail.Mobile, err)
				syncLog.FailedUsers++
				continue
			}

			if sysUser == nil {
				// 系统中不存在该用户，自动创建
				log.Info("[SyncService] 系统中不存在该用户，自动创建: phone=%s, name=%s", userDetail.Mobile, userDetail.Name)

				// 生成随机密码
				password, err := user.GenerateRandomPassword(12)
				if err != nil {
					log.Error("[SyncService] 生成随机密码失败: %v", err)
					syncLog.FailedUsers++
					continue
				}

				// 加密密码
				passwordHash, err := hashPassword(password)
				if err != nil {
					log.Error("[SyncService] 加密密码失败: %v", err)
					syncLog.FailedUsers++
					continue
				}

				// 创建用户
				dingID := userDetail.UnionID
				if dingID == "" {
					dingID = userDetail.UserID
				}

				newUser := &user.User{
					Username:     userDetail.Mobile, // 使用手机号作为用户名
					PasswordHash: passwordHash,
					Phone:        userDetail.Mobile,
					RealName:     userDetail.Name,
					Avatar:       userDetail.Avatar,
					DingID:       dingID,
					Role:         "user", // 默认用户角色
					Status:       1,      // 默认正常状态
				}

				userID, err := s.userRepo.Create(ctx, newUser)
				if err != nil {
					log.Error("[SyncService] 创建用户失败: phone=%s, err=%v", userDetail.Mobile, err)
					syncLog.FailedUsers++
					continue
				}

				log.Info("[SyncService] 自动创建用户成功: userID=%d, phone=%s, name=%s", userID, userDetail.Mobile, userDetail.Name)
				sysUser = newUser
				sysUser.ID = userID
			}

			// 更新用户同步信息
			now := time.Now().Unix()
			dingUnionID := userDetail.UnionID
			if err := s.repo.UpdateUserSyncInfo(ctx, sysUser.ID, userDetail.JobNumber, userDetail.Position, dingUnionID, now); err != nil {
				log.Error("[SyncService] 更新用户同步信息失败: userID=%d, err=%v", sysUser.ID, err)
				syncLog.FailedUsers++
				continue
			}

			// 更新用户头像和钉钉ID
			dingID := userDetail.UnionID
			if dingID == "" {
				dingID = userDetail.UserID
			}
			s.userRepo.UpdateDingInfo(ctx, sysUser.ID, dingID, userDetail.Avatar)

			// 更新用户-部门关联
			s.repo.DeleteUserDepartmentsByUserID(ctx, sysUser.ID)
			for _, deptID := range userDetail.DeptIDList {
				dept, _ := s.repo.GetDepartmentByDingID(ctx, deptID)
				if dept != nil {
					isLeader := false
					// 检查是否为部门主管
					for _, orderInfo := range userDetail.DeptOrderList {
						if orderInfo.DeptID == deptID {
							// 根据业务逻辑判断是否为Leader
							break
						}
					}
					ud := &UserDepartment{
						UserID:       sysUser.ID,
						DepartmentID: dept.ID,
						IsLeader:     isLeader,
					}
					if err := s.repo.CreateUserDepartment(ctx, ud); err != nil {
						log.Error("[SyncService] 创建用户-部门关联失败: userID=%d, deptID=%d, err=%v", sysUser.ID, dept.ID, err)
					}
				}
			}

			syncLog.SyncedUsers++
		}
	}

	// 更新同步日志
	syncLog.Status = "success"
	endAt := time.Now().Unix()
	syncLog.EndAt = &endAt
	if err := s.repo.UpdateSyncLog(ctx, syncLog); err != nil {
		log.Error("[SyncService] 更新同步日志失败: %v", err)
	}

	log.Info("[SyncService] 用户同步完成: total=%d, synced=%d, failed=%d",
		syncLog.TotalUsers, syncLog.SyncedUsers, syncLog.FailedUsers)

	return syncLog, nil
}

// SyncAll 完整同步（部门 + 用户 + 离职处理）
func (s *service) SyncAll(ctx *gin.Context) (*SyncLog, error) {
	log.Info("[SyncService] 开始完整同步")

	// 创建同步日志
	syncLog := &SyncLog{
		SyncType: "full",
		Status:   "running",
		StartAt:  time.Now().Unix(),
	}
	logID, err := s.repo.CreateSyncLog(ctx, syncLog)
	if err != nil {
		return nil, fmt.Errorf("创建同步日志失败: %w", err)
	}
	syncLog.ID = logID

	// 1. 同步部门
	dingDepts, err := s.client.GetDepartmentList()
	if err != nil {
		syncLog.Status = "failed"
		syncLog.ErrorMessage = fmt.Sprintf("获取部门列表失败: %v", err)
		endAt := time.Now().Unix()
		syncLog.EndAt = &endAt
		s.repo.UpdateSyncLog(ctx, syncLog)
		return syncLog, err
	}

	syncLog.TotalDepartments = len(dingDepts)
	syncedDingIDs := []int64{}
	deptMap := map[int64]*Department{} // dingDeptID -> Department

	for _, dingDept := range dingDepts {
		existingDept, _ := s.repo.GetDepartmentByDingID(ctx, dingDept.DeptID)
		if existingDept == nil {
			newDept := &Department{
				DingDeptID:       dingDept.DeptID,
				Name:             dingDept.Name,
				ParentDingDeptID: dingDept.ParentID,
				Level:            1,
				OrderNum:         parseOrder(dingDept.Order),
				Status:           1,
			}
			if dingDept.ParentID > 0 && dingDept.ParentID != dingDept.DeptID {
				parentDept, _ := s.repo.GetDepartmentByDingID(ctx, dingDept.ParentID)
				if parentDept != nil {
					parentID := parentDept.ID
					newDept.ParentID = &parentID
					newDept.Level = parentDept.Level + 1
				}
			}
			id, err := s.repo.CreateDepartment(ctx, newDept)
			if err != nil {
				syncLog.FailedDepartments++
				continue
			}
			newDept.ID = id
			deptMap[dingDept.DeptID] = newDept
			syncLog.SyncedDepartments++
		} else {
			existingDept.Name = dingDept.Name
			existingDept.ParentDingDeptID = dingDept.ParentID
			existingDept.OrderNum = parseOrder(dingDept.Order)
			existingDept.Status = 1
			if dingDept.ParentID > 0 && dingDept.ParentID != dingDept.DeptID {
				parentDept, _ := s.repo.GetDepartmentByDingID(ctx, dingDept.ParentID)
				if parentDept != nil {
					parentID := parentDept.ID
					existingDept.ParentID = &parentID
					existingDept.Level = parentDept.Level + 1
				}
			} else {
				existingDept.ParentID = nil
				existingDept.Level = 1
			}
			s.repo.UpdateDepartment(ctx, existingDept)
			deptMap[dingDept.DeptID] = existingDept
			syncLog.SyncedDepartments++
		}
		syncedDingIDs = append(syncedDingIDs, dingDept.DeptID)
	}

	// 停用不在钉钉中的部门
	if len(syncedDingIDs) > 0 {
		s.repo.DeactivateDepartments(ctx, syncedDingIDs)
	}

	// 2. 同步用户
	processedUsers := map[string]bool{}
	for _, dept := range deptMap {
		if dept.Status != 1 {
			continue
		}

		dingUsers, err := s.client.GetDepartmentUserList(dept.DingDeptID)
		if err != nil {
			log.Error("[SyncService] 获取部门用户列表失败: deptID=%d, err=%v", dept.DingDeptID, err)
			continue
		}

		for _, dingUser := range dingUsers {
			if processedUsers[dingUser.UserID] {
				continue
			}
			processedUsers[dingUser.UserID] = true
			syncLog.TotalUsers++

			userDetail, err := s.client.GetUserDetail(dingUser.UserID)
			if err != nil {
				syncLog.FailedUsers++
				continue
			}

			if userDetail.Mobile == "" {
				syncLog.FailedUsers++
				continue
			}

			sysUser, _ := s.userRepo.GetByPhone(ctx, userDetail.Mobile)
			if sysUser == nil {
				// 系统中不存在该用户，自动创建
				log.Info("[SyncService] 系统中不存在该用户，自动创建: phone=%s, name=%s", userDetail.Mobile, userDetail.Name)

				// 生成随机密码
				password, err := user.GenerateRandomPassword(12)
				if err != nil {
					log.Error("[SyncService] 生成随机密码失败: %v", err)
					syncLog.FailedUsers++
					continue
				}

				// 加密密码
				passwordHash, err := hashPassword(password)
				if err != nil {
					log.Error("[SyncService] 加密密码失败: %v", err)
					syncLog.FailedUsers++
					continue
				}

				// 创建用户
				dingID := userDetail.UnionID
				if dingID == "" {
					dingID = userDetail.UserID
				}

				newUser := &user.User{
					Username:     userDetail.Mobile, // 使用手机号作为用户名
					PasswordHash: passwordHash,
					Phone:        userDetail.Mobile,
					RealName:     userDetail.Name,
					Avatar:       userDetail.Avatar,
					DingID:       dingID,
					Role:         "user", // 默认用户角色
					Status:       1,      // 默认正常状态
				}

				userID, err := s.userRepo.Create(ctx, newUser)
				if err != nil {
					log.Error("[SyncService] 创建用户失败: phone=%s, err=%v", userDetail.Mobile, err)
					syncLog.FailedUsers++
					continue
				}

				log.Info("[SyncService] 自动创建用户成功: userID=%d, phone=%s, name=%s", userID, userDetail.Mobile, userDetail.Name)
				sysUser = newUser
				sysUser.ID = userID
			}

			// 更新用户信息
			now := time.Now().Unix()
			dingUnionID := userDetail.UnionID
			s.repo.UpdateUserSyncInfo(ctx, sysUser.ID, userDetail.JobNumber, userDetail.Position, dingUnionID, now)

			dingID := userDetail.UnionID
			if dingID == "" {
				dingID = userDetail.UserID
			}
			s.userRepo.UpdateDingInfo(ctx, sysUser.ID, dingID, userDetail.Avatar)

			// 更新用户-部门关联
			s.repo.DeleteUserDepartmentsByUserID(ctx, sysUser.ID)
			for _, deptID := range userDetail.DeptIDList {
				if targetDept, ok := deptMap[deptID]; ok {
					ud := &UserDepartment{
						UserID:       sysUser.ID,
						DepartmentID: targetDept.ID,
						IsLeader:     false,
					}
					s.repo.CreateUserDepartment(ctx, ud)
				}
			}

			syncLog.SyncedUsers++
		}
	}

	// 3. 处理离职用户（2天未同步）
	twoDaysAgo := time.Now().Unix() - 2*24*3600
	inactiveUserIDs, _ := s.repo.GetUsersNotSyncedSince(ctx, twoDaysAgo)
	if len(inactiveUserIDs) > 0 {
		s.repo.DeactivateUsers(ctx, inactiveUserIDs)
		syncLog.DeactivatedUsers = len(inactiveUserIDs)
		log.Info("[SyncService] 禁用离职用户数量: %d", len(inactiveUserIDs))
	}

	// 更新同步日志
	syncLog.Status = "success"
	endAt := time.Now().Unix()
	syncLog.EndAt = &endAt
	s.repo.UpdateSyncLog(ctx, syncLog)

	log.Info("[SyncService] 完整同步完成: depts=%d/%d, users=%d/%d, deactivated=%d",
		syncLog.SyncedDepartments, syncLog.TotalDepartments,
		syncLog.SyncedUsers, syncLog.TotalUsers, syncLog.DeactivatedUsers)

	return syncLog, nil
}

// DeactivateInactiveUsers 手动触发离职用户处理
func (s *service) DeactivateInactiveUsers(ctx *gin.Context) (int, error) {
	log.Info("[SyncService] 开始处理离职用户")

	twoDaysAgo := time.Now().Unix() - 2*24*3600
	inactiveUserIDs, err := s.repo.GetUsersNotSyncedSince(ctx, twoDaysAgo)
	if err != nil {
		return 0, fmt.Errorf("查询未同步用户失败: %w", err)
	}

	if len(inactiveUserIDs) == 0 {
		log.Info("[SyncService] 没有需要处理的离职用户")
		return 0, nil
	}

	if err := s.repo.DeactivateUsers(ctx, inactiveUserIDs); err != nil {
		return 0, fmt.Errorf("禁用用户失败: %w", err)
	}

	log.Info("[SyncService] 禁用离职用户数量: %d", len(inactiveUserIDs))
	return len(inactiveUserIDs), nil
}

// GetSyncStatus 获取同步状态
func (s *service) GetSyncStatus(ctx *gin.Context) (*SyncStatusResponse, error) {
	latestLog, err := s.repo.GetLatestSyncLog(ctx)
	if err != nil {
		return nil, err
	}

	status := &SyncStatusResponse{
		IsRunning: false,
	}

	if latestLog != nil {
		status.LastSyncAt = &latestLog.StartAt
		status.LastSyncStatus = latestLog.Status
		if latestLog.Status == "running" {
			status.IsRunning = true
		}
	}

	return status, nil
}

// GetSyncLogs 获取同步日志列表
func (s *service) GetSyncLogs(ctx *gin.Context, req *SyncLogListRequest) (*SyncLogListResponse, error) {
	logs, total, err := s.repo.ListSyncLogs(ctx, req)
	if err != nil {
		return nil, err
	}

	return &SyncLogListResponse{
		List:  logs,
		Total: total,
		Page:  req.Page,
		Limit: req.PageSize,
	}, nil
}

// ListDepartments 获取部门列表
func (s *service) ListDepartments(ctx *gin.Context) ([]*Department, error) {
	return s.repo.ListDepartments(ctx)
}

// GetUserDepartments 获取用户所属部门
func (s *service) GetUserDepartments(ctx *gin.Context, userID int64) ([]*Department, error) {
	return s.repo.GetUserDepartments(ctx, userID)
}

// parseOrder 解析排序值
func parseOrder(order int64) int {
	return int(order)
}

// hashPassword 加密密码
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}
