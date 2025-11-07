package controller

import (
	"HRbackend/config"
	"HRbackend/constant/share"
	models "HRbackend/model"
	"HRbackend/utils"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func Login(c *gin.Context) {

	var req models.LoginReq

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid input", "error": err.Error()})
		return
	}

	// Find user by phone
	var user models.User
	if err := config.DB.Where("contact = ? AND is_active = ?", req.Contact, 1).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid contact or password"})
		return
	}

	// Check password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid phone or password"})
		return
	}

	// JWT Token generation
	expirationTime := time.Now().Add(7 * 24 * time.Hour)
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"phone":   user.Contact,
		"role_id": user.RoleID,
		"exp":     expirationTime.Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString(utils.Jwtkey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Token generation failed"})
		return
	}

	// Send response to client
	c.JSON(http.StatusOK, gin.H{
		"message": "Logged in successfully",
		"user": gin.H{
			"id":      user.ID,
			"name":    user.NameKh,
			"phone":   user.Contact,
			"role_id": user.RoleID,
		},
		"token": tokenStr,
	})
}
func Register(c *gin.Context) {
	var input models.UserReqInsert

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hashedPassword := utils.HashPassword(input.Password)

	tx := config.DB.Begin()
	if tx.Error != nil {
		c.JSON(500, gin.H{"error": tx.Error.Error()})
		return
	}

	emp := models.Employee{
		BranchID:         input.BranchID,
		NameEn:           input.NameEn,
		NameKh:           input.NameKh,
		Gender:           input.Gender,
		Dob:              input.Dob,
		Contact:          input.Contact,
		NationalIDNumber: input.NationalIDNumber,
		VillageID:        input.VillageID,
		RoleID:           input.RoleID,
		HireDate:         input.HireDate,
		Type:             input.Type,
	}

	if err := tx.Create(&emp).Error; err != nil {
		tx.Rollback()
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	user := models.User{
		BranchID:         input.BranchID,
		NameEn:           input.NameEn,
		NameKh:           input.NameKh,
		UserName:         input.UserName,
		Email:            input.Email,
		Password:         hashedPassword, // ✅ Use hashed
		Gender:           input.Gender,
		Dob:              input.Dob,
		Contact:          input.Contact,
		NationalIDNumber: input.NationalIDNumber,
		VillageID:        input.VillageID,
		RoleID:           input.RoleID,
		EmployeeID:       int(emp.ID),
	}

	if err := tx.Create(&user).Error; err != nil {
		tx.Rollback()
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	employeeshift := models.EmployeeShift{
		EmployeeID: int(emp.ID),
		ShiftID:    input.ShiftID,
	}

	if err := tx.Create(&employeeshift).Error; err != nil {
		tx.Rollback()
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	salary := models.Salary{
		EmployeeShiftID: employeeshift.ID,
		BaseSalary:      input.BaseSalary,
		WorkedDay:       input.WorkedDay,
		DailyRate:       float64(input.BaseSalary) / float64(input.WorkedDay),
		EffectTiveDate:  time.Now(), // field type must be time.Time
	}

	if err := tx.Create(&salary).Error; err != nil {
		tx.Rollback()
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	tx.Commit()
	c.JSON(201, gin.H{"message": "User registered successfully"})
}
func ChangeStatusUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result := config.DB.Model(&models.User{}).Where("id =?", id).Update("is_active", gorm.Expr("1 - is_active"))

	if result.Error != nil {
		c.JSON(500, gin.H{"error": result.Error.Error()})
		return

	}
	if result.RowsAffected == 0 {
		share.RespondError(c, http.StatusNotFound, result.Error.Error())
		return
	}
	c.JSON(http.StatusOK, result)
}
func UpdateUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {

		share.RespondError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	var updateuser models.UserReqUpdate
	if err := c.ShouldBindJSON(&updateuser); err != nil {

		share.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	result := config.DB.Model(&models.User{}).Where("id = ?", id).Updates(updateuser)

	if result.RowsAffected == 0 {
		share.RespondError(c, http.StatusBadRequest, "អ្នកប្រេីប្រាស់រកមិនឃេីញឬមិនមានអ្វីត្រូវកែ")
		return
	}

	share.ResponeSuccess(c, http.StatusOK, "អ្នកប្រេីប្រាស់ត្រូវបានកែប្រែ")
}
func GetUser(c *gin.Context) {
	var users []models.UserResponse

	branchID := c.Query("branch_id")
	name := c.Query("name")
	roleID := c.Query("role_id")
	isActive := c.Query("is_active")

	db := config.DB.Table("users").Select(`
        users.id AS id,
        branches.id AS branch_id,
        branches.name AS branch_name,
        users.name_en AS name_en,
        users.name_kh AS name_kh,
        users.username AS username,
        users.email AS email,
        users.gender AS gender,
        users.dob AS dob,
        users.contact AS contact,
        users.national_id_number AS national_id_number,
        users.is_active AS is_active,
        provinces.id AS province_id,
        provinces.name AS province_name,
        districts.id AS district_id,
        districts.name AS district_name,
        communces.id AS commune_id,
        communces.name AS commune_name,
        villages.id AS village_id,
        villages.name AS village_name,
        roles.id AS role_id,
        roles.display_name AS role_name
    `).
		Joins("INNER JOIN villages ON villages.id = users.village_id").
		Joins("INNER JOIN communces ON communces.id = villages.communce_id").
		Joins("INNER JOIN districts ON districts.id = communces.district_id").
		Joins("INNER JOIN provinces ON provinces.id = districts.province_id").
		Joins("INNER JOIN branches ON branches.id = users.branch_id").
		Joins("INNER JOIN roles ON roles.id = users.role_id")

	if branchID != "" {
		db = db.Where("users.branch_id = ?", branchID)
	}

	if name != "" {
		db = db.Where("users.name_en LIKE ? OR users.name_kh LIKE ?", "%"+name+"%", "%"+name+"%")
	}

	if roleID != "" {
		db = db.Where("users.role_id = ?", roleID)
	}

	if isActive != "" {
		db = db.Where("users.is_active = ?", isActive)
	}

	db = db.Order("id desc")

	if err := db.Scan(&users).Error; err != nil {

		share.RespondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	share.RespondDate(c, http.StatusOK, users)
}
