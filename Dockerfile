# 使用预装了科学计算包的基础镜像，避免复杂的依赖安装
FROM python:3.11-slim

# 设置工作目录
WORKDIR /app

# 简化安装过程，直接安装所有Python依赖
RUN pip install --no-cache-dir -i https://mirrors.aliyun.com/pypi/simple/ fastapi geopandas shapely uvicorn

# 复制应用程序文件和GeoJSON文件
COPY geo.py .
COPY china_province.geojson .
COPY china_city.geojson .
COPY china_district.geojson .

# 设置环境变量，用于FastAPI应用
ENV PYTHONUNBUFFERED=1

# 暴露FastAPI默认端口
EXPOSE 8890

# 设置启动命令，使用uvicorn运行FastAPI应用
CMD ["uvicorn", "geo:app", "--host", "0.0.0.0", "--port", "8890"]