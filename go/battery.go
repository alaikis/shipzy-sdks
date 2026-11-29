package zymeup

// Battery Passport（电池数字护照）客户端。
// Change: compliance-battery-followups-closure
//
// payload 使用 map[string]interface{} 透传，不为 Annex XIII 71 项写死类型。
import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"time"
)

type BatteryPassportClient struct {
	client *Client
}

func NewBatteryPassportClient(c *Client) *BatteryPassportClient {
	return &BatteryPassportClient{client: c}
}

func (c *BatteryPassportClient) ListModels(category string) ([]map[string]interface{}, error) {
	params := map[string]interface{}{}
	if category != "" {
		params["category"] = category
	}
	return c.list("/api/v1/battery-passport/models" + buildQueryString(params))
}

func (c *BatteryPassportClient) CreateModel(data map[string]interface{}) (map[string]interface{}, error) {
	return c.post("/api/v1/battery-passport/models", data)
}

func (c *BatteryPassportClient) ListUnits(category string) ([]map[string]interface{}, error) {
	params := map[string]interface{}{}
	if category != "" {
		params["category"] = category
	}
	return c.list("/api/v1/battery-passport/units" + buildQueryString(params))
}

func (c *BatteryPassportClient) CreateUnit(data map[string]interface{}) (map[string]interface{}, error) {
	return c.post("/api/v1/battery-passport/units", data)
}

func (c *BatteryPassportClient) GetUnit(ubi string) (map[string]interface{}, error) {
	return c.get("/api/v1/battery-passport/units/" + ubi)
}

// SubmitRecord 提交 DPP 数据点记录（manufacturer）。
func (c *BatteryPassportClient) SubmitRecord(ubi string, data map[string]interface{}) (map[string]interface{}, error) {
	return c.post("/api/v1/battery-passport/units/"+ubi+"/records", data)
}

// Register 提交 UBI 索引注册（manufacturer/importer）。
func (c *BatteryPassportClient) Register(ubi string, data map[string]interface{}) (map[string]interface{}, error) {
	return c.post("/api/v1/battery-passport/units/"+ubi+"/register", data)
}

func (c *BatteryPassportClient) ListEvents(ubi string) ([]map[string]interface{}, error) {
	return c.list("/api/v1/battery-passport/units/" + ubi + "/events")
}

func (c *BatteryPassportClient) CreateEvent(ubi string, data map[string]interface{}) (map[string]interface{}, error) {
	return c.post("/api/v1/battery-passport/units/"+ubi+"/events", data)
}

func (c *BatteryPassportClient) ListFieldDefinitions(category string) ([]map[string]interface{}, error) {
	return c.list("/api/v1/battery-passport/field-definitions?category=" + category)
}

// UploadAttachment 上传单体附件（multipart/form-data）。
// fieldKey 可选，必须是该品类 kind=url 的数据点。
func (c *BatteryPassportClient) UploadAttachment(ubi, fieldKey, fileName string, fileBytes []byte) (map[string]interface{}, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("file", fileName)
	if err != nil {
		return nil, fmt.Errorf("create form file: %w", err)
	}
	if _, err := part.Write(fileBytes); err != nil {
		return nil, fmt.Errorf("write file: %w", err)
	}
	if fieldKey != "" {
		if err := w.WriteField("field_key", fieldKey); err != nil {
			return nil, fmt.Errorf("write field_key: %w", err)
		}
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("close multipart writer: %w", err)
	}

	url := c.client.BaseURL + "/api/v1/battery-passport/units/" + ubi + "/attachments"
	req, err := http.NewRequest("POST", url, &buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.client.APIKey)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("User-Agent", UserAgent)

	httpClient := c.client.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	var result struct {
		Code int                    `json:"code"`
		Data map[string]interface{} `json:"data"`
	}
	if err := decodeResponse(resp, &result); err != nil {
		return nil, err
	}
	return result.Data, nil
}

func (c *BatteryPassportClient) list(path string) ([]map[string]interface{}, error) {
	resp, err := c.client.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		Code int                      `json:"code"`
		Data []map[string]interface{} `json:"data"`
	}
	if err := decodeResponse(resp, &result); err != nil {
		return nil, err
	}
	return result.Data, nil
}

func (c *BatteryPassportClient) get(path string) (map[string]interface{}, error) {
	resp, err := c.client.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		Code int                    `json:"code"`
		Data map[string]interface{} `json:"data"`
	}
	if err := decodeResponse(resp, &result); err != nil {
		return nil, err
	}
	return result.Data, nil
}

func (c *BatteryPassportClient) post(path string, data map[string]interface{}) (map[string]interface{}, error) {
	resp, err := c.client.doRequest("POST", path, data)
	if err != nil {
		return nil, err
	}
	var result struct {
		Code int                    `json:"code"`
		Data map[string]interface{} `json:"data"`
	}
	if err := decodeResponse(resp, &result); err != nil {
		return nil, err
	}
	return result.Data, nil
}
