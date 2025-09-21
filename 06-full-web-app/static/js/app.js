// 全局 JavaScript 功能

// DOM 加载完成后执行
document.addEventListener('DOMContentLoaded', function() {
    // 初始化所有功能
    initializeApp();
});

// 应用初始化
function initializeApp() {
    // 初始化工具提示
    initializeTooltips();
    
    // 初始化表单验证
    initializeFormValidation();
    
    // 初始化 AJAX 功能
    initializeAjax();
    
    // 初始化评论功能
    initializeComments();
    
    // 初始化搜索功能
    initializeSearch();
    
    console.log('Go Blog 应用已初始化');
}

// 初始化 Bootstrap 工具提示
function initializeTooltips() {
    var tooltipTriggerList = [].slice.call(document.querySelectorAll('[data-bs-toggle="tooltip"]'));
    var tooltipList = tooltipTriggerList.map(function (tooltipTriggerEl) {
        return new bootstrap.Tooltip(tooltipTriggerEl);
    });
}

// 表单验证
function initializeFormValidation() {
    // 获取所有需要验证的表单
    var forms = document.querySelectorAll('.needs-validation');
    
    // 为每个表单添加验证
    Array.prototype.slice.call(forms).forEach(function(form) {
        form.addEventListener('submit', function(event) {
            if (!form.checkValidity()) {
                event.preventDefault();
                event.stopPropagation();
            }
            form.classList.add('was-validated');
        }, false);
    });
}

// AJAX 请求封装
function initializeAjax() {
    // 设置 CSRF token（如果需要）
    const token = document.querySelector('meta[name="csrf-token"]');
    if (token) {
        window.csrfToken = token.getAttribute('content');
    }
}

// AJAX 请求函数
function makeRequest(url, options = {}) {
    const defaultOptions = {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json',
        }
    };
    
    // 添加 CSRF token
    if (window.csrfToken) {
        defaultOptions.headers['X-CSRF-Token'] = window.csrfToken;
    }
    
    const finalOptions = { ...defaultOptions, ...options };
    
    return fetch(url, finalOptions)
        .then(response => {
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            return response.json();
        })
        .catch(error => {
            console.error('请求失败:', error);
            showAlert('请求失败，请稍后重试', 'danger');
            throw error;
        });
}

// 显示警告消息
function showAlert(message, type = 'info', duration = 5000) {
    const alertContainer = document.getElementById('alert-container') || createAlertContainer();
    
    const alertElement = document.createElement('div');
    alertElement.className = `alert alert-${type} alert-dismissible fade show`;
    alertElement.innerHTML = `
        ${message}
        <button type="button" class="btn-close" data-bs-dismiss="alert"></button>
    `;
    
    alertContainer.appendChild(alertElement);
    
    // 自动移除警告
    setTimeout(() => {
        if (alertElement.parentNode) {
            alertElement.remove();
        }
    }, duration);
}

// 创建警告容器
function createAlertContainer() {
    const container = document.createElement('div');
    container.id = 'alert-container';
    container.className = 'position-fixed top-0 end-0 p-3';
    container.style.zIndex = '1050';
    document.body.appendChild(container);
    return container;
}

// 评论功能
function initializeComments() {
    // 回复按钮点击事件
    document.addEventListener('click', function(e) {
        if (e.target.classList.contains('reply-btn')) {
            e.preventDefault();
            const commentId = e.target.dataset.commentId;
            showReplyForm(commentId);
        }
    });
    
    // 点赞按钮点击事件
    document.addEventListener('click', function(e) {
        if (e.target.classList.contains('like-btn')) {
            e.preventDefault();
            const postId = e.target.dataset.postId;
            likePost(postId);
        }
    });
}

// 显示回复表单
function showReplyForm(commentId) {
    const existingForm = document.querySelector('.reply-form');
    if (existingForm) {
        existingForm.remove();
    }
    
    const commentElement = document.querySelector(`[data-comment-id="${commentId}"]`);
    const replyForm = document.createElement('div');
    replyForm.className = 'reply-form mt-3';
    replyForm.innerHTML = `
        <form class="comment-form">
            <input type="hidden" name="parent_id" value="${commentId}">
            <div class="mb-3">
                <textarea class="form-control" name="content" rows="3" placeholder="写下你的回复..." required></textarea>
            </div>
            <div class="d-flex gap-2">
                <button type="submit" class="btn btn-primary btn-sm">发表回复</button>
                <button type="button" class="btn btn-secondary btn-sm cancel-reply">取消</button>
            </div>
        </form>
    `;
    
    commentElement.appendChild(replyForm);
    
    // 取消回复
    replyForm.querySelector('.cancel-reply').addEventListener('click', function() {
        replyForm.remove();
    });
    
    // 提交回复
    replyForm.querySelector('.comment-form').addEventListener('submit', function(e) {
        e.preventDefault();
        submitComment(this);
    });
}

// 提交评论
function submitComment(form) {
    const formData = new FormData(form);
    const postId = window.location.pathname.split('/').pop();
    
    const data = {
        post_id: parseInt(postId),
        content: formData.get('content'),
        parent_id: formData.get('parent_id') ? parseInt(formData.get('parent_id')) : null
    };
    
    makeRequest(`/api/posts/${postId}/comments`, {
        method: 'POST',
        body: JSON.stringify(data)
    })
    .then(response => {
        if (response.success) {
            showAlert('评论发表成功！', 'success');
            // 重新加载评论列表
            loadComments(postId);
            form.reset();
            
            // 移除回复表单
            const replyForm = form.closest('.reply-form');
            if (replyForm) {
                replyForm.remove();
            }
        } else {
            showAlert(response.message || '评论发表失败', 'danger');
        }
    })
    .catch(error => {
        showAlert('评论发表失败，请稍后重试', 'danger');
    });
}

// 加载评论列表
function loadComments(postId) {
    makeRequest(`/api/posts/${postId}/comments`)
        .then(response => {
            if (response.success) {
                renderComments(response.data);
            }
        })
        .catch(error => {
            console.error('加载评论失败:', error);
        });
}

// 渲染评论列表
function renderComments(comments) {
    const commentsContainer = document.getElementById('comments-list');
    if (!commentsContainer) return;
    
    commentsContainer.innerHTML = '';
    
    comments.forEach(comment => {
        const commentElement = createCommentElement(comment);
        commentsContainer.appendChild(commentElement);
    });
}

// 创建评论元素
function createCommentElement(comment) {
    const div = document.createElement('div');
    div.className = 'comment mb-3';
    div.dataset.commentId = comment.id;
    
    div.innerHTML = `
        <div class="d-flex">
            <div class="flex-shrink-0">
                <img src="${comment.user.avatar || '/static/images/default-avatar.png'}" 
                     alt="${comment.user.username}" class="rounded-circle" width="40" height="40">
            </div>
            <div class="flex-grow-1 ms-3">
                <div class="d-flex justify-content-between align-items-start">
                    <div>
                        <strong class="comment-author">${comment.user.username}</strong>
                        <small class="comment-date text-muted ms-2">
                            ${new Date(comment.created_at).toLocaleString()}
                        </small>
                    </div>
                    <button class="btn btn-link btn-sm reply-btn" data-comment-id="${comment.id}">
                        <i class="fas fa-reply"></i> 回复
                    </button>
                </div>
                <div class="comment-content mt-2">${comment.content}</div>
                ${comment.replies ? comment.replies.map(reply => 
                    `<div class="comment reply mt-3">${createCommentElement(reply).innerHTML}</div>`
                ).join('') : ''}
            </div>
        </div>
    `;
    
    return div;
}

// 文章点赞
function likePost(postId) {
    makeRequest(`/api/posts/${postId}/like`, {
        method: 'POST'
    })
    .then(response => {
        if (response.success) {
            const likeBtn = document.querySelector('.like-btn');
            const likeCount = document.querySelector('.like-count');
            
            if (likeBtn && likeCount) {
                likeCount.textContent = response.data.like_count;
                likeBtn.classList.toggle('liked');
                
                if (likeBtn.classList.contains('liked')) {
                    likeBtn.innerHTML = '<i class="fas fa-heart"></i> 已赞';
                    showAlert('点赞成功！', 'success', 2000);
                } else {
                    likeBtn.innerHTML = '<i class="far fa-heart"></i> 点赞';
                    showAlert('取消点赞', 'info', 2000);
                }
            }
        } else {
            showAlert(response.message || '操作失败', 'danger');
        }
    })
    .catch(error => {
        showAlert('操作失败，请稍后重试', 'danger');
    });
}

// 搜索功能
function initializeSearch() {
    const searchForm = document.querySelector('form[action="/search"]');
    if (searchForm) {
        searchForm.addEventListener('submit', function(e) {
            const searchInput = this.querySelector('input[name="q"]');
            if (!searchInput.value.trim()) {
                e.preventDefault();
                showAlert('请输入搜索关键词', 'warning');
                searchInput.focus();
            }
        });
    }
    
    // 实时搜索建议（可选）
    const searchInput = document.querySelector('input[name="q"]');
    if (searchInput) {
        let searchTimeout;
        searchInput.addEventListener('input', function() {
            clearTimeout(searchTimeout);
            const query = this.value.trim();
            
            if (query.length >= 2) {
                searchTimeout = setTimeout(() => {
                    showSearchSuggestions(query);
                }, 300);
            } else {
                hideSearchSuggestions();
            }
        });
    }
}

// 显示搜索建议
function showSearchSuggestions(query) {
    makeRequest(`/api/search/suggestions?q=${encodeURIComponent(query)}`)
        .then(response => {
            if (response.success && response.data.length > 0) {
                renderSearchSuggestions(response.data);
            } else {
                hideSearchSuggestions();
            }
        })
        .catch(error => {
            console.error('获取搜索建议失败:', error);
        });
}

// 渲染搜索建议
function renderSearchSuggestions(suggestions) {
    let suggestionsContainer = document.getElementById('search-suggestions');
    
    if (!suggestionsContainer) {
        suggestionsContainer = document.createElement('div');
        suggestionsContainer.id = 'search-suggestions';
        suggestionsContainer.className = 'position-absolute bg-white border rounded shadow-sm w-100';
        suggestionsContainer.style.zIndex = '1000';
        
        const searchInput = document.querySelector('input[name="q"]');
        searchInput.parentNode.style.position = 'relative';
        searchInput.parentNode.appendChild(suggestionsContainer);
    }
    
    suggestionsContainer.innerHTML = suggestions.map(suggestion => 
        `<a href="/posts/${suggestion.id}" class="d-block p-2 text-decoration-none text-dark border-bottom">
            <div class="fw-bold">${suggestion.title}</div>
            <small class="text-muted">${suggestion.excerpt}</small>
        </a>`
    ).join('');
    
    suggestionsContainer.style.display = 'block';
}

// 隐藏搜索建议
function hideSearchSuggestions() {
    const suggestionsContainer = document.getElementById('search-suggestions');
    if (suggestionsContainer) {
        suggestionsContainer.style.display = 'none';
    }
}

// 点击外部隐藏搜索建议
document.addEventListener('click', function(e) {
    const searchInput = document.querySelector('input[name="q"]');
    const suggestionsContainer = document.getElementById('search-suggestions');
    
    if (searchInput && suggestionsContainer && 
        !searchInput.contains(e.target) && !suggestionsContainer.contains(e.target)) {
        hideSearchSuggestions();
    }
});

// 工具函数：格式化日期
function formatDate(dateString) {
    const date = new Date(dateString);
    const now = new Date();
    const diff = now - date;
    
    const minutes = Math.floor(diff / 60000);
    const hours = Math.floor(diff / 3600000);
    const days = Math.floor(diff / 86400000);
    
    if (minutes < 1) return '刚刚';
    if (minutes < 60) return `${minutes}分钟前`;
    if (hours < 24) return `${hours}小时前`;
    if (days < 7) return `${days}天前`;
    
    return date.toLocaleDateString();
}

// 工具函数：防抖
function debounce(func, wait) {
    let timeout;
    return function executedFunction(...args) {
        const later = () => {
            clearTimeout(timeout);
            func(...args);
        };
        clearTimeout(timeout);
        timeout = setTimeout(later, wait);
    };
}

// 工具函数：节流
function throttle(func, limit) {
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

// 导出全局函数（如果需要）
window.BlogApp = {
    makeRequest,
    showAlert,
    formatDate,
    debounce,
    throttle
};