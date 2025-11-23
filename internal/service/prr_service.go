package service

import (
	"math/rand"
	"prr/internal/models"
	"prr/internal/repository"
	"time"
)

type ReviewService struct {
	repo *repository.Repository
}

func NewReviewService(repo *repository.Repository) *ReviewService {
	return &ReviewService{repo: repo}
}

func (s *ReviewService) CreateTeam(team models.Team) error {
	return s.repo.CreateTeam(team)
}

func (s *ReviewService) GetTeam(teamName string) (*models.Team, error) {
	return s.repo.GetTeam(teamName)
}

func (s *ReviewService) SetUserActive(userID string, isActive bool) (*models.User, error) {
	return s.repo.UpdateUserActive(userID, isActive)
}

func (s *ReviewService) CreatePR(prID, prName, authorID string) (*models.PullRequest, error) {
	existingPR, _ := s.repo.GetPR(prID)
	if existingPR != nil {
		return nil, &models.BusinessError{Code: "PR_EXISTS", Message: "PR " + prID + " already exists"}
	}

	author, err := s.repo.GetUser(authorID)
	if err != nil {
		return nil, &models.BusinessError{Code: "NOT_FOUND", Message: "Resource not found"}
	}

	candidates, err := s.repo.GetTeamActiveUsers(author.TeamName)
	if err != nil {
		return nil, err
	}

	var availableReviewers []models.User
	for _, user := range candidates {
		if user.UserID != authorID {
			availableReviewers = append(availableReviewers, user)
		}
	}

	reviewers := s.selectRandomReviewers(availableReviewers, 2)

	pr := &models.PullRequest{
		PullRequestID:   prID,
		PullRequestName: prName,
		AuthorID:        authorID,
		Status:          "OPEN",
		CreatedAt:       time.Now(),
	}

	err = s.repo.CreatePR(pr, reviewers)
	if err != nil {
		return nil, err
	}

	pr.AssignedReviewers = reviewers
	return pr, nil
}

func (s *ReviewService) selectRandomReviewers(candidates []models.User, max int) []string {
	if len(candidates) == 0 {
		return []string{}
	}

	if len(candidates) <= max {
		max = len(candidates)
	}

	shuffled := make([]models.User, len(candidates))
	copy(shuffled, candidates)
	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	var reviewerIDs []string
	for i := 0; i < max; i++ {
		reviewerIDs = append(reviewerIDs, shuffled[i].UserID)
	}

	return reviewerIDs
}

func (s *ReviewService) MergePR(prID string) (*models.PullRequest, error) {
	pr, err := s.repo.GetPR(prID)
	if err != nil {
		return nil, &models.BusinessError{Code: "NOT_FOUND", Message: "PR not found"}
	}

	if pr.Status == "MERGED" {
		return pr, nil
	}

	now := time.Now()
	pr.Status = "MERGED"
	pr.MergedAt = &now

	err = s.repo.UpdatePR(pr)
	if err != nil {
		return nil, err
	}

	return pr, nil
}

func (s *ReviewService) ReassignReviewer(prID, oldUserID string) (*models.PullRequest, string, error) {
	pr, err := s.repo.GetPR(prID)
	if err != nil {
		return nil, "", &models.BusinessError{Code: "NOT_FOUND", Message: "PR not found"}
	}

	if pr.Status == "MERGED" {
		return nil, "", &models.BusinessError{Code: "PR_MERGED", Message: "cannot reassign on merged PR"}
	}

	isAssigned := false
	for _, reviewer := range pr.AssignedReviewers {
		if reviewer == oldUserID {
			isAssigned = true
			break
		}
	}

	if !isAssigned {
		return nil, "", &models.BusinessError{Code: "NOT_ASSIGNED", Message: "reviewer is not assigned to this PR"}
	}

	oldUser, err := s.repo.GetUser(oldUserID)
	if err != nil {
		return nil, "", &models.BusinessError{Code: "NOT_FOUND", Message: "User not found"}
	}

	candidates, err := s.repo.GetTeamActiveUsers(oldUser.TeamName)
	if err != nil {
		return nil, "", err
	}

	var availableCandidates []models.User
	for _, user := range candidates {
		if user.UserID != oldUserID &&
			user.UserID != pr.AuthorID &&
			!s.isUserInReviewers(user.UserID, pr.AssignedReviewers) {
			availableCandidates = append(availableCandidates, user)
		}
	}

	if len(availableCandidates) == 0 {
		return nil, "", &models.BusinessError{Code: "NO_CANDIDATE", Message: "no active replacement candidate in team"}
	}

	newReviewer := availableCandidates[rand.Intn(len(availableCandidates))]

	err = s.repo.ReplaceReviewer(prID, oldUserID, newReviewer.UserID)
	if err != nil {
		return nil, "", err
	}

	var newReviewers []string
	for _, reviewer := range pr.AssignedReviewers {
		if reviewer != oldUserID {
			newReviewers = append(newReviewers, reviewer)
		}
	}
	newReviewers = append(newReviewers, newReviewer.UserID)
	pr.AssignedReviewers = newReviewers

	return pr, newReviewer.UserID, nil
}

func (s *ReviewService) isUserInReviewers(userID string, reviewers []string) bool {
	for _, reviewer := range reviewers {
		if reviewer == userID {
			return true
		}
	}
	return false
}

func (s *ReviewService) GetUserReviews(userID string) ([]models.PullRequestShort, error) {
	return s.repo.GetPRsByReviewer(userID)
}
