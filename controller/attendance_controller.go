package controller

import (
	"HRbackend/config"
	"HRbackend/constant/share"
	"HRbackend/helper"
	models "HRbackend/model"
	"HRbackend/utils"
	"fmt"

	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// 📍 Check In Function
func CheckIn(c *gin.Context) {
	var req models.AttendanceLogRequestCreate

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 🔹 Step 1: Find EmployeeShift → get ShiftID & BranchID
	var empShift models.EmployeeShift
	if err := config.DB.First(&empShift, req.EmployeeShiftID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Employee shift not found"})
		return
	}

	// 🔹 Step 2: Find shift
	var shift models.Shift
	if err := config.DB.First(&shift, empShift.ShiftID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Shift not found"})
		return
	}

	// 🔹 Step 3: Find branch
	var branch models.Branch
	if err := config.DB.First(&branch, shift.BranchID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Branch not found"})
		return
	}

	// 🔹 Step 4: Validate distance
	distance := utils.CalculateDistance(branch.Latitude, branch.Longitude, req.Latitude, req.Longitude)
	if distance > branch.Radius {
		share.RespondError(c, http.StatusForbidden, fmt.Sprintf("You are %.2fm away from branch area", distance))
		return
	}

	// 🔹 Step 5: Check if already checked in today
	var existingLog models.AttendanceLog
	currentDate := time.Now().Format("2006-01-02")

	if err := config.DB.
		Where("employee_shift_id = ? AND check_date = ?", req.EmployeeShiftID, currentDate).
		First(&existingLog).Error; err == nil {
		// Record already exists
		c.JSON(http.StatusBadRequest, gin.H{"error": "You have already checked in today"})
		return
	}

	// 🔹 Step 6: Check if late
	layout := "15:04:05"
	now := time.Now()
	startTime, _ := time.Parse(layout, shift.StartTime)
	isLate := 0
	if now.After(startTime) {
		isLate = 1
	}

	// 🔹 Step 7: Save attendance
	log := models.AttendanceLog{
		EmployeeShiftID: req.EmployeeShiftID,
		CheckDate:       currentDate,
		CheckIn:         now.Format("15:04:05"),
		Islate:          isLate,
		BranchID:        branch.ID,
		Status:          1,
	}

	if err := config.DB.Create(&log).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Check-in successful", "is_late": isLate})
}

func CheckOut(c *gin.Context) {
	var req models.AttendanceLogRequestCreate

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 🔹 Step 1: Get employee shift
	var empShift models.EmployeeShift
	if err := config.DB.First(&empShift, req.EmployeeShiftID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Employee shift not found"})
		return
	}

	// 🔹 Step 2: Get shift
	var shift models.Shift
	if err := config.DB.First(&shift, empShift.ShiftID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Shift not found"})
		return
	}

	// 🔹 Step 3: Get branch
	var branch models.Branch
	if err := config.DB.First(&branch, shift.BranchID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Branch not found"})
		return
	}

	// 🔹 Step 4: Validate location
	distance := utils.CalculateDistance(branch.Latitude, branch.Longitude, req.Latitude, req.Longitude)
	if distance > branch.Radius {

		share.RespondError(c, http.StatusForbidden, "You are not in the branch area")
		return
	}

	// 🔹 Step 5: Compare checkout time correctly
	layout := "15:04:05"
	now := time.Now()

	endTimeParsed, _ := time.Parse(layout, shift.EndTime)

	// combine today's date with shift end time
	endTime := time.Date(
		now.Year(), now.Month(), now.Day(),
		endTimeParsed.Hour(), endTimeParsed.Minute(), endTimeParsed.Second(),
		0, now.Location(),
	)

	isLeftEarly := 0
	if now.Before(endTime) {
		isLeftEarly = 1
	}

	// 🔹 Step 6: Update existing attendance record (today)
	var log models.AttendanceLog
	if err := config.DB.Where("employee_shift_id = ? AND check_date = ? AND status = ?", req.EmployeeShiftID, now.Format("2006-01-02"), 1).First(&log).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Attendance record not found"})
		return
	}

	log.CheckOut = now.Format("15:04:05")
	log.IsLeftEarly = isLeftEarly
	log.Status = 0 // Example: 0 = checked out

	if err := config.DB.Save(&log).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	share.ResponeSuccess(c, http.StatusOK, "Check-out success ")
}
func GetAttendanceLog(c *gin.Context) {
	var attendance []models.AttendanceResponse

	branchID := c.Query("branch_id")
	isLate := c.Query("islate")
	isLeftEarly := c.Query("isleftearly")
	name := c.Query("name")
	startDate := c.Query("start_date") // e.g., 2025-10-01
	endDate := c.Query("end_date")     // e.g., 2025-10-31

	db := config.DB.Table("attendance_logs").
		Select(`
			attendance_logs.id AS id,
			attendance_logs.employee_shift_id AS employee_shift_id,
			attendance_logs.check_date AS check_date,
			attendance_logs.check_in AS check_in,
			attendance_logs.check_out AS check_out,
			attendance_logs.is_late AS is_late,
			attendance_logs.is_left_early AS is_left_early,
			branches.id AS branch_id,
			branches.name AS branch_name,
			attendance_logs.status AS status,
			employees.name_en AS name_en,
			employees.name_kh AS name_kh,
			roles.id AS role_id,
			roles.display_name AS role_name,
			employees.type AS type,
			shifts.id AS shift_id,
			shifts.name AS shift_name,
			shifts.start_time AS start_time,
			shifts.end_time AS end_time
		`).
		Joins("INNER JOIN employee_shifts ON employee_shifts.id = attendance_logs.employee_shift_id").
		Joins("INNER JOIN shifts ON shifts.id = employee_shifts.shift_id").
		Joins("INNER JOIN employees ON employees.id = employee_shifts.employee_id").
		Joins("INNER JOIN branches ON branches.id = attendance_logs.branch_id").
		Joins("INNER JOIN roles ON roles.id = employees.role_id")

	// Optional filters
	if branchID != "" {
		db = db.Where("attendance_logs.branch_id = ?", branchID)
	}
	if isLate != "" {
		db = db.Where("attendance_logs.is_late = ?", isLate)
	}
	if isLeftEarly != "" {
		db = db.Where("attendance_logs.is_left_early = ?", isLeftEarly)
	}
	if name != "" {
		db = db.Where("employees.name_en LIKE ? OR employees.name_kh LIKE ?", "%"+name+"%", "%"+name+"%")
	}

	// ✅ Date range filter (new)
	if startDate != "" && endDate != "" {
		db = db.Where("attendance_logs.check_date BETWEEN ? AND ?", startDate, endDate)
	} else if startDate != "" {
		db = db.Where("attendance_logs.check_date >= ?", startDate)
	} else if endDate != "" {
		db = db.Where("attendance_logs.check_date <= ?", endDate)
	}
	db = db.Order("attendance_logs.id desc")

	if err := db.Scan(&attendance).Error; err != nil {
		share.RespondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	for i := range attendance {
		attendance[i].CheckDate = helper.FormatDate(attendance[i].CheckDate)
	}

	share.RespondDate(c, http.StatusOK, attendance)
}
