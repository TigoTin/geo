import geopandas as gpd
from shapely.geometry import Point
import os
from fastapi import FastAPI
import logging

app = FastAPI()

# 配置日志记录
logging.basicConfig(level=logging.ERROR)
logger = logging.getLogger(__name__)

# 加载 GeoJSON 文件
package_dir = os.path.dirname(__file__)

geo_data_p = gpd.read_file(os.path.join(package_dir, "china_province.geojson"))
geo_data_c = gpd.read_file(os.path.join(package_dir, "china_city.geojson"))
geo_data_d = gpd.read_file(os.path.join(package_dir, "china_district.geojson"))

# 离线逆地理编码
def regeo(latitude, longitude, path=""):
    source = "Internal"
    # 使用全局变量作为默认值
    current_geo_data_p = geo_data_p
    current_geo_data_c = geo_data_c
    current_geo_data_d = geo_data_d
    
    if path:
        try:
            source = "External"
            geojson_file_p = os.path.join(path, "china_province.geojson")
            geojson_file_c = os.path.join(path, "china_city.geojson")
            geojson_file_d = os.path.join(path, "china_district.geojson")
            current_geo_data_p = gpd.read_file(geojson_file_p)
            current_geo_data_c = gpd.read_file(geojson_file_c)
            current_geo_data_d = gpd.read_file(geojson_file_d)
        except Exception as e:
            logger.error("Error loading external GeoJSON files: %s", str(e))
            data = {
                "status": 0,
                "source": source,
                "Info": "External geographic data package not found.",
                "address": {
                    "province": None,
                    "province_code": None,
                    "city": None,
                    "city_code": None,
                    "district": None,
                    "district_code": None
                }
            }
            return data

    # 创建一个坐标点
    point = Point(longitude, latitude)

    # 判断坐标点属于哪个区域
    matched_region_p = current_geo_data_p[current_geo_data_p.contains(point)]
    matched_region_c = current_geo_data_c[current_geo_data_c.contains(point)]
    matched_region_d = current_geo_data_d[current_geo_data_d.contains(point)]

    try:
        data = {
            "status": 1 if not matched_region_p.empty and not matched_region_c.empty and not matched_region_d.empty else 0,
            "source": source,
            "info": "Successfully retrieved address." if not matched_region_p.empty and not matched_region_c.empty and not matched_region_d.empty else "Address not retrieved; coordinates are outside of China or beyond the scope of the coordinate database.",
            "address": {
                "province": matched_region_p.iloc[0]['name'] if not matched_region_p.empty else None,
                "province_code": matched_region_p.iloc[0]['gb'] if not matched_region_p.empty else None,
                "city": matched_region_c.iloc[0]['name'] if not matched_region_c.empty else None,
                "city_code": matched_region_c.iloc[0]['gb'] if not matched_region_c.empty else None,
                "district": matched_region_d.iloc[0]['name'] if not matched_region_d.empty else None,
                "district_code": matched_region_d.iloc[0]['gb'] if not matched_region_d.empty else None
            }
        }
        return data
    except Exception as e:
        logger.error("Error retrieving address: %s", str(e))
        data = {
            "status": 0,
            "source": source,
            "info": "Address not retrieved; coordinates are outside of China or beyond the scope of the coordinate database.",
            "address": {
                "province": None,
                "province_code": None,
                "city": None,
                "city_code": None,
                "district": None,
                "district_code": None
            }
        }
    return data

@app.get("/regeo/")
async def get_regeo(latitude: float, longitude: float, path: str = ""):
    """
    提供离线逆地理编码的接口。

    - **latitude**: 纬度
    - **longitude**: 经度
    - **path**: GeoJSON 文件路径，默认为空
    """
    result = regeo(latitude, longitude, path)
    return result