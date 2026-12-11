package http

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/pratamaze/golang-backend-architecture/internal/apperror"
	"github.com/pratamaze/golang-backend-architecture/internal/model"
	"github.com/pratamaze/golang-backend-architecture/internal/usecase"
)

// ArticleController translates article HTTP requests to use case calls.
type ArticleController struct {
	articles *usecase.ArticleUsecase
}

// NewArticleController creates an article controller.
func NewArticleController(articles *usecase.ArticleUsecase) *ArticleController {
	return &ArticleController{articles: articles}
}

// Create handles POST /articles.
func (c *ArticleController) Create(ctx *gin.Context) {
	var input model.CreateArticleInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		writeError(ctx, apperror.New(apperror.Invalid, err))
		return
	}

	article, err := c.articles.Create(ctx.Request.Context(), input)
	if err != nil {
		writeError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, article)
}

// GetByID handles GET /articles/:id.
func (c *ArticleController) GetByID(ctx *gin.Context) {
	id, err := articleID(ctx)
	if err != nil {
		writeError(ctx, err)
		return
	}

	article, err := c.articles.GetByID(ctx.Request.Context(), id)
	if err != nil {
		writeError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, article)
}

// Update handles PUT /articles/:id.
func (c *ArticleController) Update(ctx *gin.Context) {
	id, err := articleID(ctx)
	if err != nil {
		writeError(ctx, err)
		return
	}

	var input model.UpdateArticleInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		writeError(ctx, apperror.New(apperror.Invalid, err))
		return
	}

	article, err := c.articles.Update(ctx.Request.Context(), id, input)
	if err != nil {
		writeError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, article)
}

func articleID(ctx *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, apperror.New(apperror.Invalid, strconv.ErrSyntax)
	}
	return id, nil
}
