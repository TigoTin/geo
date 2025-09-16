package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/geojson"
	"github.com/paulmach/orb/planar"
)

// GeoData 存储地理数据
type GeoData struct {
	Provinces *geojson.FeatureCollection
	Cities    *geojson.FeatureCollection
	Districts *geojson.FeatureCollection
}

// AddressInfo 地址信息结构
type AddressInfo struct {
	Province     *string `json:"province"`
	ProvinceCode *string `json:"province_code"`
	City         *string `json:"city"`
	CityCode     *string `json:"city_code"`
	District     *string `json:"district"`
	DistrictCode *string `json:"district_code"`
}

// RegeoResponse 逆地理编码响应结构
type RegeoResponse struct {
	Status  int         `json:"status"`
	Source  string      `json:"source"`
	Info    string      `json:"info"`
	Address AddressInfo `json:"address"`
}

var globalGeoData *GeoData

// 初始化地理数据
func initGeoData() error {
	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current directory: %w", err)
	}

	provinces, err := loadGeoJSON(filepath.Join(dir, "china_province.geojson"))
	if err != nil {
		return fmt.Errorf("failed to load province data: %w", err)
	}

	cities, err := loadGeoJSON(filepath.Join(dir, "china_city.geojson"))
	if err != nil {
		return fmt.Errorf("failed to load city data: %w", err)
	}

	districts, err := loadGeoJSON(filepath.Join(dir, "china_district.geojson"))
	if err != nil {
		return fmt.Errorf("failed to load district data: %w", err)
	}

	globalGeoData = &GeoData{
		Provinces: provinces,
		Cities:    cities,
		Districts: districts,
	}

	log.Println("GeoJSON data loaded successfully")
	return nil
}

// 加载GeoJSON文件
func loadGeoJSON(filename string) (*geojson.FeatureCollection, error) {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", filename, err)
	}

	fc, err := geojson.UnmarshalFeatureCollection(data)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal GeoJSON from %s: %w", filename, err)
	}

	return fc, nil
}

// 根据路径加载外部地理数据
func loadExternalGeoData(path string) (*GeoData, error) {
	provinces, err := loadGeoJSON(filepath.Join(path, "china_province.geojson"))
	if err != nil {
		return nil, err
	}

	cities, err := loadGeoJSON(filepath.Join(path, "china_city.geojson"))
	if err != nil {
		return nil, err
	}

	districts, err := loadGeoJSON(filepath.Join(path, "china_district.geojson"))
	if err != nil {
		return nil, err
	}

	return &GeoData{
		Provinces: provinces,
		Cities:    cities,
		Districts: districts,
	}, nil
}

// 在FeatureCollection中查找包含指定点的Feature
func findContainingFeature(fc *geojson.FeatureCollection, point orb.Point) *geojson.Feature {
	for _, feature := range fc.Features {
		if geometry := feature.Geometry; geometry != nil {
			switch geom := geometry.(type) {
			case orb.Polygon:
				if planar.PolygonContains(geom, point) {
					return feature
				}
			case orb.MultiPolygon:
				if planar.MultiPolygonContains(geom, point) {
					return feature
				}
			}
		}
	}
	return nil
}

// 从Feature中获取属性值
func getFeatureProperty(feature *geojson.Feature, key string) *string {
	if feature == nil || feature.Properties == nil {
		return nil
	}

	if value, exists := feature.Properties[key]; exists {
		if str, ok := value.(string); ok {
			return &str
		}
	}
	return nil
}

// 执行逆地理编码
func regeo(latitude, longitude float64, path string) RegeoResponse {
	source := "Internal"
	geoData := globalGeoData

	// 如果提供了外部路径，尝试加载外部数据
	if path != "" {
		source = "External"
		externalData, err := loadExternalGeoData(path)
		if err != nil {
			log.Printf("Error loading external GeoJSON files: %v", err)
			return RegeoResponse{
				Status:  0,
				Source:  source,
				Info:    "External geographic data package not found.",
				Address: AddressInfo{},
			}
		}
		geoData = externalData
	}

	// 创建点坐标
	point := orb.Point{longitude, latitude}

	// 查找包含该点的区域
	matchedProvince := findContainingFeature(geoData.Provinces, point)
	matchedCity := findContainingFeature(geoData.Cities, point)
	matchedDistrict := findContainingFeature(geoData.Districts, point)

	// 构建响应
	status := 0
	info := "Address not retrieved; coordinates are outside of China or beyond the scope of the coordinate database."

	if matchedProvince != nil && matchedCity != nil && matchedDistrict != nil {
		status = 1
		info = "Successfully retrieved address."
	}

	address := AddressInfo{
		Province:     getFeatureProperty(matchedProvince, "name"),
		ProvinceCode: getFeatureProperty(matchedProvince, "gb"),
		City:         getFeatureProperty(matchedCity, "name"),
		CityCode:     getFeatureProperty(matchedCity, "gb"),
		District:     getFeatureProperty(matchedDistrict, "name"),
		DistrictCode: getFeatureProperty(matchedDistrict, "gb"),
	}

	return RegeoResponse{
		Status:  status,
		Source:  source,
		Info:    info,
		Address: address,
	}
}
