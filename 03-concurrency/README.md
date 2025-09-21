# 阶段三：并发编程

## 学习目标
- 理解 Go 语言的并发模型
- 掌握 Goroutine 的创建和使用
- 学会 Channel 通信机制
- 了解常用的并发模式
- 掌握同步原语的使用

## 学习内容

### 1. Goroutine 基础
- [ ] Goroutine 的概念和创建
- [ ] Goroutine 的生命周期
- [ ] Goroutine 调度器
- [ ] 匿名 Goroutine

### 2. Channel 通信
- [ ] Channel 的创建和使用
- [ ] 有缓冲和无缓冲 Channel
- [ ] Channel 的方向性
- [ ] select 语句

### 3. 并发模式
- [ ] Worker Pool 模式
- [ ] Pipeline 模式
- [ ] Fan-in/Fan-out 模式
- [ ] 超时和取消模式

### 4. 同步原语
- [ ] sync.Mutex 互斥锁
- [ ] sync.RWMutex 读写锁
- [ ] sync.WaitGroup 等待组
- [ ] sync.Once 单次执行

### 5. Context 包
- [ ] Context 的概念
- [ ] Context 的传递
- [ ] 超时控制
- [ ] 取消信号

## 实践项目
1. 并发下载器
2. 生产者-消费者系统
3. Web 爬虫
4. 聊天服务器

## 预计学习时间
2 周 (每天 1-2 小时)

## 重要概念
- **CSP模型**: Communicating Sequential Processes
- **不要通过共享内存来通信，而要通过通信来共享内存**
- **并发不是并行**: 并发是同时处理很多事情，并行是同时做很多事情