package routes

import (
	"HRbackend/controller"
	"HRbackend/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// Public routes
	r.POST("/login", controller.Login)
	// Protected routes
	auth := r.Group("/")
	auth.Use(middleware.AuthMiddleware())
	{
		// user
		auth.POST("//register", middleware.PermissionMiddleware("add-user"), controller.Register)
		auth.PUT("/chnagestatususer/:id", middleware.PermissionMiddleware("change-status-user"), controller.ChangeStatusUser)
		auth.PUT("/updateuser/:id", middleware.PermissionMiddleware("update-user"), controller.UpdateUser)
		auth.GET("/viewuser", middleware.PermissionMiddleware("view-user"), controller.Getuserv2)
		auth.GET("/viewuser1", middleware.PermissionMiddleware("view-user"), controller.GetUser)

		// shift
		auth.POST("shift", middleware.PermissionMiddleware("add-shift"), controller.CreateShift)
		auth.GET("viewshift", middleware.PermissionMiddleware("view-shift"), controller.GetShift)
		auth.GET("viewshiftbybranchid/:id", middleware.PermissionMiddleware("view-shift"), controller.GetShiftByBranchID)

		// employee
		auth.GET("viewemployee", middleware.PermissionMiddleware("view-employee"), controller.GetEmployee)
		auth.PUT("editemployee/:id", middleware.PermissionMiddleware("edit-employee"), controller.UpdateEmployee)
		auth.PUT("changestatusemployee/:id", middleware.PermissionMiddleware("change-status-employee"), controller.ChangeStatusEmployee)

		// province
		auth.GET("viewprovince", middleware.PermissionMiddleware("view-province"), controller.GetProvince)
		// district
		auth.GET("viewdistrict/:id", middleware.PermissionMiddleware("view-district"), controller.GetDistrict)
		// communce
		auth.GET("viewcommunce/:id", middleware.PermissionMiddleware("view-communce"), controller.GetCommunes)
		// village
		auth.GET("viewvillage/:id", middleware.PermissionMiddleware("view-village"), controller.GetVillage)

		// branch
		auth.POST("addbranch", middleware.PermissionMiddleware("add-branch"), controller.CreateBranch)
		auth.GET("viewbranch", middleware.PermissionMiddleware("view-branch"), controller.GetBranch)
		auth.PUT("editbranch/:id", middleware.PermissionMiddleware("edit-branch"), controller.UpdateBranch)
		auth.PUT("/changestatusbranch/:id", middleware.PermissionMiddleware("change-status-branch"), controller.ChnageStatusBranch)

		// role
		auth.GET("viewrole", middleware.PermissionMiddleware("view-role"), controller.GetRole)
		auth.POST("addrole", middleware.PermissionMiddleware("add-role"), controller.CreateRole)
		auth.PUT("changestatusrole/:id", middleware.PermissionMiddleware("change-status-role"), controller.ChangeStatusRole)
		auth.PUT("editrole/:id", middleware.PermissionMiddleware("edit-role"), controller.UpdateRole)

		// rolepermission
		auth.POST("addpermissiontorole", middleware.PermissionMiddleware("add-role"), controller.CreateRolePermissions)
		auth.DELETE("deletepermissionrole", middleware.PermissionMiddleware("add-role"), controller.DeleteRolePermission)
		auth.GET("viewrolehaspermission/:id", middleware.PermissionMiddleware("view-role-permission"), controller.GetRolePermission)

		// employeeshift
		auth.PUT("editemployeeshift/:id", middleware.PermissionMiddleware("edit-employee-shift"), controller.UpdateEmployeeShift)
		auth.POST("employee-shift/:employeeshiftid/salary/:salaryid", middleware.PermissionMiddleware("add-employee-shift"), controller.CreateEmployeeShift)
		auth.GET("viewemployeeshift", middleware.PermissionMiddleware("view-shift"), controller.GetEmployeeShiftByuserLogin)

		// salary
		auth.PUT("editsalary/:id", middleware.PermissionMiddleware("edit-salary"), controller.UpdateSalary)

		// attendance
		auth.POST("checkin", middleware.PermissionMiddleware("check-in"), controller.CheckIn)
		auth.POST("checkout", middleware.PermissionMiddleware("check-out"), controller.CheckOut)
		auth.GET("viewattendance", middleware.PermissionMiddleware("view-attendance"), controller.GetAttendanceLog)

		// loan
		auth.POST("addloan", middleware.PermissionMiddleware("add-loan"), controller.CreateLoan)
		auth.GET("viewloan", middleware.PermissionMiddleware("view-loan"), controller.GetLoan)
		auth.PUT("editloan/:id", middleware.PermissionMiddleware("edit-loan"), controller.UpdateLoan)

		// leave
		auth.POST("addleave", middleware.PermissionMiddleware("add-leave"), controller.CreateLeave)
		auth.GET("viewleave", middleware.PermissionMiddleware("view-leave"), controller.GetLeave)
		auth.PUT("changestatusleave/:id", middleware.PermissionMiddleware("edit-leave"), controller.ChangeStatusLeave)
		auth.PUT("updateleave/:id", middleware.PermissionMiddleware("edit-leave"), controller.UpdateLeave)

		// Payroll
		auth.GET("viewpayroll", middleware.PermissionMiddleware("view-payroll"), controller.GetSummaryForPayroll)
		auth.POST("addpayroll", middleware.PermissionMiddleware("add-payroll"), controller.CreatePayroll)

	}
}
