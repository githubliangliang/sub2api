## ADDED Requirements

### Requirement: v0.2.27 S09 golang.org/x/image CVE 安全维护升级至 v0.45.0

后端依赖 SHALL 将 golang.org/x/image 升级至 v0.45.0 以修复已知 CVE，且保持 MVS 图中除该模块外零其它依赖变化及头像缩放等功能无回归。

#### Scenario: S09 现有消费者触发目标行为

- **WHEN** 已存在的调用路径收到本簇涉及的合法请求或状态变化
- **THEN** 后端依赖 SHALL 将 golang.org/x/image 升级至 v0.45.0 以修复已知 CVE，且保持 MVS 图中除该模块外零其它依赖变化及头像缩放等功能无回归。

#### Scenario: S09 边界与正常对照保持

- **WHEN** 验证相关正常请求、错误、取消、重试及资源/数据边界
- **THEN** 实施后核对 go list -m all 仅 golang.org/x/image 变化、go mod verify 通过、user_service 头像缩放/格式边界测试、golang.org/x/image/draw 包测试、全量 55 包 unit/embed build/golangci-lint 通过。
- **AND** 隔离临时 -modfile 仅证明评估期可行性，不等于升级完成；不得顺带升级其它 Go/前端依赖或改动 Go 1.27.4。
