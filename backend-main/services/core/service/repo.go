package service

import (
	"context"

	"github.com/socialhooksocial/backend/pkg/errors"
)

type HomeRepo interface {
	GetHome(ctx context.Context) errors.Response
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
