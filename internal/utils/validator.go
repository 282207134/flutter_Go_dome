package utils

import (
	"fmt"
	"reflect"
	"strings"
	"github.com/go-playground/validator/v10"
)

// Validator 验证器实例
var validate = validator.New()

// ValidateStruct 验证结构体
func ValidateStruct(s interface{}) error {
	err := validate.Struct(s)
	if err == nil {
		return nil
	}
	
	// 转换验证错误为更友好的格式
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		var errorMessages []string
		for _, e := range validationErrors {
			errorMessages = append(errorMessages, getErrorMessage(e))
		}
		return fmt.Errorf(strings.Join(errorMessages, "; "))
	}
	
	return err
}

// getErrorMessage 获取验证错误消息
func getErrorMessage(e validator.FieldError) string {
	field := e.Field()
	tag := e.Tag()
	param := e.Param()
	
	switch tag {
	case "required":
		return fmt.Sprintf("%s 是必填字段", field)
	case "min":
		return fmt.Sprintf("%s 长度不能少于 %s", field, param)
	case "max":
		return fmt.Sprintf("%s 长度不能超过 %s", field, param)
	case "email":
		return fmt.Sprintf("%s 必须是有效的邮箱地址", field)
	case "len":
		return fmt.Sprintf("%s 长度必须为 %s", field, param)
	case "numeric":
		return fmt.Sprintf("%s 必须是数字", field)
	case "alpha":
		return fmt.Sprintf("%s 只能包含字母", field)
	case "alphanum":
		return fmt.Sprintf("%s 只能包含字母和数字", field)
	case "oneof":
		return fmt.Sprintf("%s 必须是以下值之一: %s", field, param)
	case "url":
		return fmt.Sprintf("%s 必须是有效的URL", field)
	case "uuid":
		return fmt.Sprintf("%s 必须是有效的UUID", field)
	case "datetime":
		return fmt.Sprintf("%s 必须是有效的日期时间格式", field)
	case "gte":
		return fmt.Sprintf("%s 必须大于或等于 %s", field, param)
	case "gt":
		return fmt.Sprintf("%s 必须大于 %s", field, param)
	case "lte":
		return fmt.Sprintf("%s 必须小于或等于 %s", field, param)
	case "lt":
		return fmt.Sprintf("%s 必须小于 %s", field, param)
	default:
		return fmt.Sprintf("%s 验证失败: %s", field, tag)
	}
}

// ValidateVar 验证单个变量
func ValidateVar(field interface{}, tag string) error {
	err := validate.Var(field, tag)
	if err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			if len(validationErrors) > 0 {
				return fmt.Errorf(getErrorMessage(validationErrors[0]))
			}
		}
		return err
	}
	return nil
}

// RegisterCustomValidation 注册自定义验证
func RegisterCustomValidation(tag string, fn validator.Func) error {
	return validate.RegisterValidation(tag, fn)
}

// 自定义验证函数示例

// ValidatePassword 自定义密码验证
func ValidatePassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()
	
	// 密码长度至少8位
	if len(password) < 8 {
		return false
	}
	
	// 包含至少一个数字
	hasNumber := false
	for _, char := range password {
		if char >= '0' && char <= '9' {
			hasNumber = true
			break
		}
	}
	
	// 包含至少一个字母
	hasLetter := false
	for _, char := range password {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') {
			hasLetter = true
			break
		}
	}
	
	return hasNumber && hasLetter
}

// ValidateUsername 自定义用户名验证
func ValidateUsername(fl validator.FieldLevel) bool {
	username := fl.Field().String()
	
	// 长度3-20位
	if len(username) < 3 || len(username) > 20 {
		return false
	}
	
	// 只能包含字母、数字、下划线
	for _, char := range username {
		if !((char >= 'a' && char <= 'z') || 
			 (char >= 'A' && char <= 'Z') || 
			 (char >= '0' && char <= '9') || 
			 char == '_') {
			return false
		}
	}
	
	// 不能以下划线开头或结尾
	if strings.HasPrefix(username, "_") || strings.HasSuffix(username, "_") {
		return false
	}
	
	return true
}

// ValidatePhone 自定义手机号验证
func ValidatePhone(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	
	// 简单的中国手机号验证
	if len(phone) != 11 {
		return false
	}
	
	if !strings.HasPrefix(phone, "1") {
		return false
	}
	
	for _, char := range phone {
		if char < '0' || char > '9' {
			return false
		}
	}
	
	return true
}

// ValidateIDCard 自定义身份证号验证
func ValidateIDCard(fl validator.FieldLevel) bool {
	idCard := fl.Field().String()
	
	// 18位身份证
	if len(idCard) == 18 {
		// 前17位是数字
		for i := 0; i < 17; i++ {
			if idCard[i] < '0' || idCard[i] > '9' {
				return false
			}
		}
		// 最后一位是数字或X
		last := idCard[17]
		return (last >= '0' && last <= '9') || last == 'X' || last == 'x'
	}
	
	// 15位身份证
	if len(idCard) == 15 {
		for _, char := range idCard {
			if char < '0' || char > '9' {
				return false
			}
		}
		return true
	}
	
	return false
}

// GetStructFields 获取结构体的所有字段名
func GetStructFields(s interface{}) []string {
	t := reflect.TypeOf(s)
	var fields []string
	
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		// 获取json标签作为字段名，如果没有则使用字段名
		jsonTag := field.Tag.Get("json")
		if jsonTag != "" && jsonTag != "-" {
			// 处理json标签中的选项（如 omitempty）
			if idx := strings.Index(jsonTag, ","); idx != -1 {
				jsonTag = jsonTag[:idx]
			}
			fields = append(fields, jsonTag)
		} else {
			fields = append(fields, field.Name)
		}
	}
	
	return fields
}

// ValidateRequiredFields 验证必填字段
func ValidateRequiredFields(data map[string]interface{}, requiredFields []string) error {
	var missingFields []string
	
	for _, field := range requiredFields {
		if value, exists := data[field]; !exists || value == nil || value == "" {
			missingFields = append(missingFields, field)
		}
	}
	
	if len(missingFields) > 0 {
		return fmt.Errorf("缺少必填字段: %s", strings.Join(missingFields, ", "))
	}
	
	return nil
}

// ValidateFieldLength 验证字段长度
func ValidateFieldLength(value string, minLength, maxLength int) error {
	length := len(value)
	
	if minLength > 0 && length < minLength {
		return fmt.Errorf("长度不能少于 %d 位", minLength)
	}
	
	if maxLength > 0 && length > maxLength {
		return fmt.Errorf("长度不能超过 %d 位", maxLength)
	}
	
	return nil
}

// ValidateEnum 验证枚举值
func ValidateEnum(value string, allowedValues []string) error {
	for _, allowed := range allowedValues {
		if value == allowed {
			return nil
		}
	}
	return fmt.Errorf("值必须是以下之一: %s", strings.Join(allowedValues, ", "))
}