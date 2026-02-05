package routes

import (
	"github.com/akhilnasimk/Billsplitter/config/DB"
	"github.com/akhilnasimk/Billsplitter/internal/controllers"
	sql "github.com/akhilnasimk/Billsplitter/internal/repositories/SQL"
	"github.com/akhilnasimk/Billsplitter/internal/services"
	"github.com/gin-gonic/gin"
)

func RegisterRoutesrg(rg *gin.Engine) {
	api := rg.Group("/api/v1")

	api.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"message": "working",
		})
	})

	//User Serive Routes
	// repositories
	userRepo := sql.CreateNewUserRepo(DB.Db)
	// Services
	userservice := services.CreateNewUserService(userRepo)
	//Controller
	usercontroller := controllers.CreateNewUserController(userservice)

	//user routes
	user := api.Group("/user")
	{
		user.POST("/", usercontroller.CreateUser)
		user.GET("/", usercontroller.GetAllUsers)
		user.GET("/:id", usercontroller.GetUserByID)
	}

	//**************************************************

	//All aplit-groupe routes
	//repo
	grouprepo := sql.NewGroupRepository(DB.Db)
	groupmembersrepo := sql.NewGroupMemberRepository(DB.Db)
	//service
	groupservice := services.NewGroupService(grouprepo)
	groupmemberservice := services.NewGroupMemberService(groupmembersrepo)
	//controller
	groupcontroller := controllers.NewGroupController(groupservice)
	groupmembercontroller := controllers.NewGroupMemberController(groupmemberservice)
	group := api.Group("/group")
	{
		{
			group.POST("/", groupcontroller.CreateGroup)
			group.GET("/", groupcontroller.GetAllGroups)
			group.GET("/:id", groupcontroller.GetGroupByID)
			group.POST("/:groupId/members", groupmembercontroller.AddUserToGroup)
			group.DELETE("/:groupId/members/:userId", groupmembercontroller.RemoveUserFromGroup)

		}
	}

	//all Expenece Routes
	//repo
	expeneserepo := sql.NewExpenseRepository(DB.Db)

	//service
	expeneseservice := services.NewExpenseService(DB.Db, expeneserepo)

	//controller
	expenesecontroller := controllers.NewExpenseController(expeneseservice)

	api.POST("/expenses", expenesecontroller.CreateExpense)
	api.GET("/users/:id/balance", expenesecontroller.GetBalances)

}
