package middleware

import (
    "fmt"
    "time"
    "github.com/gin-gonic/gin"
)

// CORS 跨域中间件
func CORS() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 设置CORS头
        c.Header("Access-Control-Allow-Origin", "*") // 生产环境应该设置具体域名
        c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
        c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, X-Requested-With")
        c.Header("Access-Control-Expose-Headers", "Content-Length, Access-Control-Allow-Origin, Access-Control-Allow-Headers, Content-Type")
        c.Header("Access-Control-Allow-Credentials", "true")
        
        // 处理预检请求
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        
        c.Next()
    }
}

// RequestLogger 请求日志中间件（更详细的版本）
func RequestLogger() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 开始时间
        startTime := time.Now()
        
        // 处理请求
        c.Next()
        
        // 结束时间
        endTime := time.Now()
        
        // 执行时间
        latencyTime := endTime.Sub(startTime)
        
        // 请求方式
        reqMethod := c.Request.Method
        
        // 请求路由
        reqUri := c.Request.RequestURI
        
        // 状态码
        statusCode := c.Writer.Status()
        
        // 请求IP
        clientIP := c.ClientIP()
        
        // 请求大小
        reqSize := c.Request.ContentLength
        
        // 响应大小
        respSize := c.Writer.Size()
        
        // 获取请求ID（如果有的话）
        requestID, _ := c.Get("request_id")
        
        // 构建日志消息
        logMessage := fmt.Sprintf(
            "[Request] ID:%v | Method:%s | URI:%s | Status:%d | Latency:%v | ClientIP:%s | ReqSize:%d | RespSize:%d",
            requestID,
            reqMethod,
            reqUri,
            statusCode,
            latencyTime,
            clientIP,
            reqSize,
            respSize,
        )
        
        // 根据状态码选择日志级别
        if statusCode >= 500 {
            fmt.Printf("ERROR %s\n", logMessage)
        } else if statusCode >= 400 {
            fmt.Printf("WARN %s\n", logMessage)
        } else {
            fmt.Printf("INFO %s\n", logMessage)
        }
    }
}

// SlowQuery 慢查询检测中间件
func SlowQuery(threshold time.Duration) gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next()
        duration := time.Since(start)
        
        if duration > threshold {
            fmt.Printf("SLOW QUERY: %s %s took %v (threshold: %v)\n",
                c.Request.Method, c.Request.URL.Path, duration, threshold)
        }
    }
}