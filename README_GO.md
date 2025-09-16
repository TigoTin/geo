# Geo API - Golang版本

这是将原Python FastAPI版本改写为Golang Gin框架的地理编码服务。

## 项目结构

```
.
├── main.go              # 主应用文件，Gin路由设置
├── regeo.go            # 逆地理编码核心逻辑
├── go.mod              # Go模块依赖文件
├── Dockerfile.go       # Golang版本的Dockerfile
├── china_province.geojson  # 省级地理数据
├── china_city.geojson     # 市级地理数据
└── china_district.geojson # 区级地理数据
```

## 功能特性

- 基于Gin框架的高性能HTTP服务
- 离线逆地理编码功能
- 支持省、市、区三级地理边界查询
- 支持外部GeoJSON数据路径配置
- 容器化部署支持

## 依赖库

- `github.com/gin-gonic/gin` - HTTP Web框架
- `github.com/paulmach/orb` - 地理空间数据处理

## 快速开始

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 运行服务

```bash
go run .
```

服务将在 `http://localhost:8890` 启动

### 3. 使用Docker

使用Golang版本的Dockerfile：

```bash
# 构建镜像
docker build -f Dockerfile.go -t geo-api-go .

# 运行容器
docker run -d -p 8890:8890 geo-api-go
```

## API接口

### 逆地理编码

**端点:** `GET /regeo/`

**参数:**
- `latitude` (必需): 纬度
- `longitude` (必需): 经度  
- `path` (可选): 外部GeoJSON文件路径

**示例请求:**
```bash
curl "http://localhost:8890/regeo/?latitude=39.9042&longitude=116.4074"
```

**响应格式:**
```json
{
  "status": 1,
  "source": "Internal",
  "info": "Successfully retrieved address.",
  "address": {
    "province": "北京市",
    "province_code": "110000",
    "city": "北京市",
    "city_code": "110100",
    "district": "东城区",
    "district_code": "110101"
  }
}
```

### 健康检查

**端点:** `GET /health`

**响应:**
```json
{
  "status": "healthy",
  "service": "geo-api"
}
```

## 与Python版本的差异

1. **性能:** Go版本具有更好的并发性能和更低的内存占用
2. **部署:** 编译后的二进制文件，部署更简单
3. **依赖:** 无需Python运行时环境
4. **错误处理:** 更严格的类型检查和错误处理

## 测试

项目包含一个PowerShell测试脚本，可以快速验证API功能：

```powershell
# 确保服务正在运行
.\geo-api.exe

# 在另一个终端中运行测试
.\test_api.ps1
```

## 性能对比

与Python版本相比，Go版本具有以下优势：

- **启动速度**: 更快的应用启动时间
- **内存占用**: 更低的内存使用量
- **并发性能**: 更好的并发处理能力
- **部署简便**: 单一可执行文件，无需运行时环境

## 开发说明

- Go版本使用`orb`库进行地理空间计算
- 支持Polygon和MultiPolygon几何类型
- 自动处理CORS跨域请求
- 提供详细的错误信息和日志记录
- 与原Python版本API完全兼容

## 故障排除

**编译错误**
```bash
# 确保Go模块正确初始化
go mod tidy

# 确保没有非Go文件干扰编译
# Dockerfile应该命名为Dockerfile.golang而不是Dockerfile.go
```

**运行时错误**
```bash
# 确保GeoJSON文件存在
ls *.geojson

# 检查端口是否被占用
netstat -an | findstr :8890
```