package repository

import (
	"prr/internal/models"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateTeam(team models.Team) error {
	return r.db.Transaction(func(tx *gorm.DB) error {

		var count int64
		err := r.db.Model(&models.Team{}).Where("team_name = ?", team.TeamName).Count(&count).Error
		if err != nil {
			return err
		}

		if count > 0 {
			return &models.BusinessError{
				Code:    "TEAM_EXISTS",
				Message: "Team " + team.TeamName + " already exists",
			}
		}

		if err := tx.Create(&team).Error; err != nil {
			return err
		}

		for _, member := range team.Members {
			var existingUser models.User
			if err := tx.Where("user_id = ?", member.UserID).First(&existingUser).Error; err == nil {
				if err := tx.Model(&existingUser).Updates(models.User{
					Username: member.Username,
					TeamName: team.TeamName,
					IsActive: member.IsActive,
				}).Error; err != nil {
					return err
				}
			} else {
				user := models.User{
					UserID:   member.UserID,
					Username: member.Username,
					TeamName: team.TeamName,
					IsActive: member.IsActive,
				}
				if err := tx.Create(&user).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (r *Repository) GetTeam(teamName string) (*models.Team, error) {
	var team models.Team
	if err := r.db.Where("team_name = ?", teamName).First(&team).Error; err != nil {
		return nil, err
	}

	var members []models.User
	if err := r.db.Where("team_name = ?", teamName).Find(&members).Error; err != nil {
		return nil, err
	}

	var teamMembers []models.TeamMember
	for _, user := range members {
		teamMembers = append(teamMembers, models.TeamMember{
			UserID:   user.UserID,
			Username: user.Username,
			IsActive: user.IsActive,
		})
	}

	team.Members = teamMembers
	return &team, nil
}

func (r *Repository) UpdateUserActive(userID string, isActive bool) (*models.User, error) {
	var user models.User
	if err := r.db.Where("user_id = ?", userID).First(&user).Error; err != nil {
		return nil, err
	}

	user.IsActive = isActive
	if err := r.db.Save(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *Repository) GetUser(userID string) (*models.User, error) {
	var user models.User
	if err := r.db.Where("user_id = ?", userID).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) GetTeamActiveUsers(teamName string) ([]models.User, error) {
	var users []models.User
	if err := r.db.Where("team_name = ? AND is_active = ?", teamName, true).Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func (r *Repository) CreatePR(pr *models.PullRequest, reviewers []string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(pr).Error; err != nil {
			return err
		}

		for _, reviewerID := range reviewers {
			reviewer := models.PRReviewer{
				PullRequestID: pr.PullRequestID,
				UserID:        reviewerID,
			}
			if err := tx.Create(&reviewer).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *Repository) GetPR(prID string) (*models.PullRequest, error) {
	var pr models.PullRequest
	if err := r.db.Where("pull_request_id = ?", prID).First(&pr).Error; err != nil {
		return nil, err
	}

	var reviewers []models.PRReviewer
	if err := r.db.Where("pull_request_id = ?", prID).Find(&reviewers).Error; err != nil {
		return nil, err
	}

	var reviewerIDs []string
	for _, reviewer := range reviewers {
		reviewerIDs = append(reviewerIDs, reviewer.UserID)
	}
	pr.AssignedReviewers = reviewerIDs

	return &pr, nil
}

func (r *Repository) UpdatePR(pr *models.PullRequest) error {
	return r.db.Save(pr).Error
}

func (r *Repository) ReplaceReviewer(prID, oldUserID, newUserID string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("pull_request_id = ? AND user_id = ?", prID, oldUserID).Delete(&models.PRReviewer{}).Error; err != nil {
			return err
		}

		newReviewer := models.PRReviewer{
			PullRequestID: prID,
			UserID:        newUserID,
		}
		return tx.Create(&newReviewer).Error
	})
}

func (r *Repository) GetPRsByReviewer(userID string) ([]models.PullRequestShort, error) {
	var prs []models.PullRequestShort

	err := r.db.Table("pull_requests").
		Joins("JOIN pr_reviewers ON pull_requests.pull_request_id = pr_reviewers.pull_request_id").
		Where("pr_reviewers.user_id = ?", userID).
		Select("pull_requests.pull_request_id, pull_requests.pull_request_name, pull_requests.author_id, pull_requests.status").
		Find(&prs).Error

	return prs, err
}
