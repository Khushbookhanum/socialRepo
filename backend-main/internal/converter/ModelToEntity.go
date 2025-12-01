package converter

import (
	"github.com/socialhooksocial/backend/entity"
	"github.com/socialhooksocial/backend/model"
)

func UserModelToUserEntity(m model.User) entity.User {
	e := entity.User{
		ID:          m.ID,
		Email:       m.Email,
		Name:        m.Name.String,
		Username:    m.Username,
		Mobile:      m.Mobile.String,
		Gender:      m.Gender.String,
		Dob:         m.Dob.String,
		Bio:         m.Bio.String,
		Website:     m.Website.String,
		AccountType: m.AccountType.String,
		IsVerified:  m.IsVerified.String,
		Status:      m.Status.String,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt.Time,
		DeletedAt:   m.DeletedAt.Time,
	}
	return e
}

func RoleModelToRoleEntity(m model.Role) entity.Role {
	e := entity.Role{
		ID:        m.ID,
		Name:      m.Name,
		Code:      m.Code,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt.Time,
		DeletedAt: m.DeletedAt.Time,
	}
	return e
}

func OtpModelToOtpEntity(m model.Otp) entity.Otp {
	e := entity.Otp{
		ID:        m.ID,
		UUID:      m.UUID.String,
		Otp:       m.Otp,
		SentTo:    m.SentTo,
		SentOn:    m.SentOn,
		OtpFor:    m.OtpFor,
		IsUsed:    m.IsUsed,
		ExpiresOn: m.ExpiresOn,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt.Time,
		DeletedAt: m.DeletedAt.Time,
	}
	return e
}

func UserRoleModelToUserRoleEntity(m model.UserRole) entity.UserRole {
	e := entity.UserRole{
		ID:        m.ID,
		UserID:    m.UserID,
		RoleID:    m.RoleID,
		CreatedAt: m.CreatedAt,
		DeletedAt: m.DeletedAt.Time,
	}
	return e
}

func PostModelToPostEntity(m model.Post) entity.Post {
	e := entity.Post{
		ID:            m.ID,
		UserID:        m.UserID,
		Caption:       m.Caption.String,
		Location:      m.Location.String,
		LikesCount:    m.LikesCount,
		CommentsCount: m.CommentsCount,
		CreatedAt:     m.CreatedAt,
		UpdatedAt:     m.UpdatedAt.Time,
		DeletedAt:     m.DeletedAt.Time,
	}
	return e
}

func FollowerModelToFollowerEntity(m model.Follower) entity.Follower {
	e := entity.Follower{
		ID:         m.ID,
		UserID:     m.UserID,
		FollowerID: m.FollowerID,
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt.Time,
		DeletedAt:  m.DeletedAt.Time,
	}
	return e
}

func InterestModelToInterestEntity(m model.Interest) entity.Interest {
	e := entity.Interest{
		ID:        m.ID,
		Name:      m.Name,
		Emoji:     m.Emoji.String,
		Sequence:  m.Sequence,
		CreatedAt: m.CreatedAt,
		DeletedAt: m.DeletedAt.Time,
	}
	return e
}

func PostCommentModelToPostCommentEntity(m model.PostComment) entity.PostComment {
	e := entity.PostComment{
		ID:            m.ID,
		PostID:        m.PostID,
		UserID:        m.UserID,
		PostCommentID: int(m.PostCommentID.Int64),
		Comment:       m.Comment,
		Status:        m.Status,
		CreatedAt:     m.CreatedAt,
		UpdatedAt:     m.UpdatedAt.Time,
		DeletedAt:     m.DeletedAt.Time,
	}
	return e
}

func PostLikeModelToPostLikeEntity(m model.PostLike) entity.PostLike {
	e := entity.PostLike{
		ID:        m.ID,
		PostID:    m.PostID,
		UserID:    m.UserID,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt.Time,
		DeletedAt: m.DeletedAt.Time,
	}
	return e
}

func PostOriginalMediaModelToPostOriginalMediaEntity(m model.PostOriginalMedia) entity.PostOriginalMedia {
	e := entity.PostOriginalMedia{
		ID:        m.ID,
		UUID:      m.UUID.String,
		PostID:    m.PostID,
		MediaType: m.MediaType.String,
		Name:      m.Name,
		Sequence:  m.Sequence,
		MediaPath: m.MediaPath,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt.Time,
		DeletedAt: m.DeletedAt.Time,
	}
	return e
}

func PostResizedMediaModelToPostResizedMediaEntity(m model.PostResizedMedia) entity.PostResizedMedia {
	e := entity.PostResizedMedia{
		ID:              m.ID,
		PostID:          m.PostID,
		OriginalMediaID: m.OriginalMediaID,
		Name:            m.Name,
		WIDth:           m.WIDth,
		Height:          m.Height,
		MediaPath:       m.MediaPath,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt.Time,
		DeletedAt:       m.DeletedAt.Time,
	}
	return e
}

func ReportedPostModelToReportedPostEntity(m model.ReportedPost) entity.ReportedPost {
	e := entity.ReportedPost{
		ID:           m.ID,
		PostUserID:   m.PostUserID,
		PostID:       m.PostID,
		ReportedByID: m.ReportedByID,
		Reason:       m.Reason,
		CreatedAt:    m.CreatedAt,
		DeletedAt:    m.DeletedAt.Time,
	}
	return e
}

func UserInterestModelToUserInterestEntity(m model.UserInterest) entity.UserInterest {
	e := entity.UserInterest{
		ID:         m.ID,
		UserID:     m.UserID,
		InterestID: m.InterestID,
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt.Time,
		DeletedAt:  m.DeletedAt.Time,
	}
	return e
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
