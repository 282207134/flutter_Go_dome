// 工具函数
const Utils = {
    // 发送API请求
    async request(url, options = {}) {
        const defaultOptions = {
            headers: {
                'Content-Type': 'application/json',
            },
        };
        
        const finalOptions = { ...defaultOptions, ...options };
        
        try {
            const response = await fetch(url, finalOptions);
            const data = await response.json();
            
            if (!response.ok) {
                throw new Error(data.message || '请求失败');
            }
            
            return data;
        } catch (error) {
            console.error('API请求错误:', error);
            throw error;
        }
    },
    
    // 显示消息
    showMessage(message, type = 'info') {
        // 创建消息元素
        const messageDiv = document.createElement('div');
        messageDiv.className = `alert alert-${type}`;
        messageDiv.textContent = message;
        
        // 添加到页面
        const container = document.querySelector('.container');
        container.insertBefore(messageDiv, container.firstChild);
        
        // 3秒后自动移除
        setTimeout(() => {
            messageDiv.remove();
        }, 3000);
    },
    
    // 格式化日期
    formatDate(dateString) {
        const date = new Date(dateString);
        return date.toLocaleDateString('zh-CN', {
            year: 'numeric',
            month: '2-digit',
            day: '2-digit',
            hour: '2-digit',
            minute: '2-digit'
        });
    },
    
    // 获取URL参数
    getUrlParam(name) {
        const urlParams = new URLSearchParams(window.location.search);
        return urlParams.get(name);
    },
    
    // 防抖函数
    debounce(func, wait) {
        let timeout;
        return function executedFunction(...args) {
            const later = () => {
                clearTimeout(timeout);
                func(...args);
            };
            clearTimeout(timeout);
            timeout = setTimeout(later, wait);
        };
    },
    
    // 节流函数
    throttle(func, limit) {
        let inThrottle;
        return function() {
            const args = arguments;
            const context = this;
            if (!inThrottle) {
                func.apply(context, args);
                inThrottle = true;
                setTimeout(() => inThrottle = false, limit);
            }
        };
    }
};

// 页面加载完成后执行
document.addEventListener('DOMContentLoaded', function() {
    console.log('Gin学习项目页面加载完成');
    
    // 初始化页面功能
    initializePage();
});

// 初始化页面
function initializePage() {
    // 为所有API链接添加点击事件
    const apiLinks = document.querySelectorAll('.api-link');
    apiLinks.forEach(link => {
        link.addEventListener('click', handleApiLinkClick);
    });
    
    // 初始化表单
    const forms = document.querySelectorAll('form');
    forms.forEach(form => {
        form.addEventListener('submit', handleFormSubmit);
    });
    
    // 初始化按钮
    const buttons = document.querySelectorAll('.btn');
    buttons.forEach(button => {
        button.addEventListener('click', handleButtonClick);
    });
}

// 处理API链接点击
async function handleApiLinkClick(e) {
    e.preventDefault();
    const url = e.target.getAttribute('href');
    
    if (!url || url === '#') return;
    
    try {
        Utils.showMessage('正在请求API...', 'info');
        const data = await Utils.request(url);
        
        // 显示成功消息
        Utils.showMessage('API请求成功', 'success');
        
        // 如果有数据，显示在控制台
        if (data.data) {
            console.log('API响应数据:', data.data);
        }
        
    } catch (error) {
        Utils.showMessage(error.message, 'danger');
    }
}

// 处理表单提交
async function handleFormSubmit(e) {
    e.preventDefault();
    
    const form = e.target;
    const formData = new FormData(form);
    const url = form.getAttribute('action');
    const method = form.getAttribute('method') || 'POST';
    
    try {
        Utils.showMessage('正在提交表单...', 'info');
        
        let data;
        if (form.enctype === 'multipart/form-data') {
            // 文件上传
            data = await Utils.request(url, {
                method: method,
                body: formData
            });
        } else {
            // 普通表单
            const jsonData = {};
            formData.forEach((value, key) => {
                jsonData[key] = value;
            });
            
            data = await Utils.request(url, {
                method: method,
                body: JSON.stringify(jsonData)
            });
        }
        
        Utils.showMessage('表单提交成功', 'success');
        console.log('表单响应数据:', data);
        
        // 重置表单
        form.reset();
        
    } catch (error) {
        Utils.showMessage(error.message, 'danger');
    }
}

// 处理按钮点击
function handleButtonClick(e) {
    const button = e.target;
    const action = button.getAttribute('data-action');
    
    if (action) {
        switch (action) {
            case 'refresh':
                location.reload();
                break;
            case 'back':
                history.back();
                break;
            case 'scroll-top':
                window.scrollTo({ top: 0, behavior: 'smooth' });
                break;
            default:
                console.log('未知操作:', action);
        }
    }
}

// 用户管理功能
const UserManager = {
    // 获取用户列表
    async getUsers(page = 1, size = 10) {
        try {
            const data = await Utils.request(`/api/v1/users?page=${page}&size=${size}`);
            return data.data;
        } catch (error) {
            Utils.showMessage(error.message, 'danger');
            return null;
        }
    },
    
    // 创建用户
    async createUser(userData) {
        try {
            const data = await Utils.request('/api/v1/register', {
                method: 'POST',
                body: JSON.stringify(userData)
            });
            Utils.showMessage('用户创建成功', 'success');
            return data.data;
        } catch (error) {
            Utils.showMessage(error.message, 'danger');
            return null;
        }
    },
    
    // 更新用户
    async updateUser(userId, userData) {
        try {
            const data = await Utils.request(`/api/v1/users/${userId}`, {
                method: 'PUT',
                body: JSON.stringify(userData)
            });
            Utils.showMessage('用户更新成功', 'success');
            return data.data;
        } catch (error) {
            Utils.showMessage(error.message, 'danger');
            return null;
        }
    },
    
    // 删除用户
    async deleteUser(userId) {
        if (!confirm('确定要删除这个用户吗？')) return;
        
        try {
            await Utils.request(`/api/v1/users/${userId}`, {
                method: 'DELETE'
            });
            Utils.showMessage('用户删除成功', 'success');
            return true;
        } catch (error) {
            Utils.showMessage(error.message, 'danger');
            return false;
        }
    }
};

// 文件上传功能
const FileUploader = {
    // 单文件上传
    async uploadFile(file) {
        const formData = new FormData();
        formData.append('file', file);
        
        try {
            const data = await Utils.request('/api/v1/upload', {
                method: 'POST',
                body: formData
            });
            Utils.showMessage('文件上传成功', 'success');
            return data.data;
        } catch (error) {
            Utils.showMessage(error.message, 'danger');
            return null;
        }
    },
    
    // 多文件上传
    async uploadFiles(files) {
        const formData = new FormData();
        for (let i = 0; i < files.length; i++) {
            formData.append('files', files[i]);
        }
        
        try {
            const data = await Utils.request('/api/v1/uploads', {
                method: 'POST',
                body: formData
            });
            Utils.showMessage('文件上传成功', 'success');
            return data.data;
        } catch (error) {
            Utils.showMessage(error.message, 'danger');
            return null;
        }
    }
};

// 导出工具函数供其他脚本使用
window.Utils = Utils;
window.UserManager = UserManager;
window.FileUploader = FileUploader;