package controller

import (
	"HRbackend/config"
	"HRbackend/constant/share"
	models "HRbackend/model"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetEmployee(c *gin.Context) {
	var employees []models.EmployeeResponse

	branchID := c.Query("branch_id")
	name := c.Query("name")
	roleID := c.Query("role_id")
	isActive := c.Query("is_active")
	shiftID := c.Query("shift_id")

	db := config.DB.Table("employees").Select(`
        employees.id AS id,
        branches.id AS branch_id,
        branches.name AS branch_name,
        employees.name_en AS name_en,
        employees.name_kh AS name_kh,
        employees.gender AS gender,
        employees.dob AS dob,
        employees.contact AS contact,
        employees.national_id_number AS national_id_number,
        employees.is_active AS is_active,
		employee_shifts.assign_branch_id AS assign_branch_id,
        provinces.id AS province_id,
        provinces.name AS province_name,
        districts.id AS district_id,
        districts.name AS district_name,
        communces.id AS commune_id,
        communces.name AS commune_name,
        villages.id AS village_id,
        villages.name AS village_name,
        roles.id AS role_id,
        roles.display_name AS role_name,
        employees.hire_date AS hire_date,
        employees.type AS type,
        shifts.id AS shift_id,
        shifts.name AS shift_name,
        shifts.start_time AS start_time,
        shifts.end_time AS end_time,
        employee_shifts.id AS employee_shift_id,
        salaries.id AS salary_id,
        salaries.base_salary AS base_salary,
        salaries.worked_day AS worked_day,
        salaries.daily_rate AS daily_rate
    `).
		Joins("INNER JOIN villages ON villages.id = employees.village_id").
		Joins("INNER JOIN communces ON communces.id = villages.communce_id").
		Joins("INNER JOIN districts ON districts.id = communces.district_id").
		Joins("INNER JOIN provinces ON provinces.id = districts.province_id").
		Joins("INNER JOIN branches ON branches.id = employees.branch_id").
		Joins("INNER JOIN roles ON roles.id = employees.role_id").
		Joins("INNER JOIN employee_shifts ON employee_shifts.employee_id = employees.id AND employee_shifts.is_active = 1").
		Joins("INNER JOIN shifts ON shifts.id = employee_shifts.shift_id").
		Joins("INNER JOIN salaries ON salaries.employee_shift_id = employee_shifts.id AND salaries.is_active = 1")

	if branchID != "" {
		db = db.Where("employees.branch_id = ?", branchID)
	}
	if name != "" {
		db = db.Where("employees.name_en LIKE ? OR employees.name_kh LIKE ?", "%"+name+"%", "%"+name+"%")
	}
	if roleID != "" {
		db = db.Where("employees.role_id = ?", roleID)
	}
	if isActive != "" {
		db = db.Where("employees.is_active = ?", isActive)
	}
	if shiftID != "" {
		db = db.Where("employee_shifts.shift_id = ?", shiftID)
	}
	db = db.Order("employees.id desc")

	if err := db.Scan(&employees).Error; err != nil {
		share.RespondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	share.RespondDate(c, http.StatusOK, employees)
}
func UpdateEmployee(c *gin.Context) {
	id := c.Param("id")
	var updateemployee models.EmployeeRequestUpdate
	if err := c.ShouldBindJSON(&updateemployee); err != nil {
		share.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}
	result := config.DB.Model(&models.Employee{}).Where("id =?", id).Updates(updateemployee)
	if result.RowsAffected == 0 {
		share.RespondError(c, http.StatusBadRequest, "បុគ្គលិករកមិនឃេីញឬមិនមានអ្វីត្រូវកែ")
		return
	}
	share.ResponeSuccess(c, 200, "បុគ្គលិកត្រូវបានកែប្រែ")
}
func ChangeStatusEmployee(c *gin.Context) {
	id := c.Param("id")

	result := config.DB.Model(&models.Employee{}).
		Where("id = ?", id).
		Update("is_active", gorm.Expr("1 - is_active"))

	if result.Error != nil {
		share.RespondError(c, http.StatusInternalServerError, result.Error.Error())
		return
	}

	if result.RowsAffected == 0 {
		share.RespondError(c, http.StatusBadRequest, "មិនមានបុគ្គលិកនេះទេ ឬក៏មិនមានការផ្លាស់ប្តូរ")
		return
	}

	share.ResponeSuccess(c, http.StatusOK, "កែប្រែបានជោគជ័យ")
}
