package zymeup

// FreightMode 海运 / 空运运输方式
type FreightMode string

const (
	FreightModeOcean FreightMode = "ocean"
	FreightModeAir   FreightMode = "air"
)

// FreightStatus 运单主状态白名单
type FreightStatus string

const (
	FreightStatusCreated   FreightStatus = "created"
	FreightStatusBooked    FreightStatus = "booked"
	FreightStatusInTransit FreightStatus = "in_transit"
	FreightStatusArrived   FreightStatus = "arrived"
	FreightStatusDelivered FreightStatus = "delivered"
	FreightStatusException FreightStatus = "exception"
	FreightStatusCancelled FreightStatus = "cancelled"
)

// FreightShipment 海运/空运运单（海运 B/L、空运 MAWB 层）
type FreightShipment struct {
	ID                 string        `json:"id"`
	MerchantID         string        `json:"merchant_id"`
	Mode               FreightMode   `json:"mode"`
	CarrierCode        string        `json:"carrier_code"`
	CarrierName        string        `json:"carrier_name"`
	BookingNo          string        `json:"booking_no"`
	MasterDocNo        string        `json:"master_doc_no"`
	HouseDocNo         string        `json:"house_doc_no"`
	OriginCode         string        `json:"origin_code"`
	DestinationCode    string        `json:"destination_code"`
	OriginName         string        `json:"origin_name"`
	DestinationName    string        `json:"destination_name"`
	VesselOrFlight     string        `json:"vessel_or_flight"`
	VoyageNo           string        `json:"voyage_no"`
	Etd                string        `json:"etd"`
	Eta                string        `json:"eta"`
	Atd                string        `json:"atd"`
	Ata                string        `json:"ata"`
	Status             FreightStatus `json:"status"`
	Incoterms          string        `json:"incoterms"`
	ContainerCount     int           `json:"container_count"`
	ContainerType      string        `json:"container_type"`
	Pieces             int           `json:"pieces"`
	GrossWeightKg      float64       `json:"gross_weight_kg"`
	ChargeableWeightKg float64       `json:"chargeable_weight_kg"`
	VolumeCbm          float64       `json:"volume_cbm"`
	Metadata           string        `json:"metadata"`
	CreatedAt          string        `json:"created_at"`
	UpdatedAt          string        `json:"updated_at"`
}

// FreightEvent 归一化后的海运/空运追踪事件
type FreightEvent struct {
	ID               string `json:"id"`
	FreightID        string `json:"freight_id"`
	CarrierEventCode string `json:"carrier_event_code"`
	CanonicalState   string `json:"canonical_state"`
	LocationCode     string `json:"location_code"`
	LocationName     string `json:"location_name"`
	OccurredAt       string `json:"occurred_at"`
	Source           string `json:"source"`
	RawPayload       string `json:"raw_payload"`
	CreatedAt        string `json:"created_at"`
	UpdatedAt        string `json:"updated_at"`
}

// FreightDetail 运单详情（运单 + 事件时间线）
type FreightDetail struct {
	Freight FreightShipment `json:"freight"`
	Events  []FreightEvent  `json:"events"`
}

// FreightListParams 运单列表查询参数
type FreightListParams struct {
	Page     int
	PageSize int
	Mode     FreightMode
	Status   FreightStatus
	Keyword  string
}

// CreateFreightParams 创建海运/空运运单请求体
type CreateFreightParams struct {
	Mode               FreightMode            `json:"mode"`
	CarrierCode        string                 `json:"carrier_code,omitempty"`
	CarrierName        string                 `json:"carrier_name,omitempty"`
	BookingNo          string                 `json:"booking_no,omitempty"`
	MasterDocNo        string                 `json:"master_doc_no"`
	HouseDocNo         string                 `json:"house_doc_no,omitempty"`
	OriginCode         string                 `json:"origin_code,omitempty"`
	DestinationCode    string                 `json:"destination_code,omitempty"`
	OriginName         string                 `json:"origin_name,omitempty"`
	DestinationName    string                 `json:"destination_name,omitempty"`
	VesselOrFlight     string                 `json:"vessel_or_flight,omitempty"`
	VoyageNo           string                 `json:"voyage_no,omitempty"`
	Etd                string                 `json:"etd,omitempty"`
	Eta                string                 `json:"eta,omitempty"`
	Atd                string                 `json:"atd,omitempty"`
	Ata                string                 `json:"ata,omitempty"`
	Status             FreightStatus          `json:"status,omitempty"`
	Incoterms          string                 `json:"incoterms,omitempty"`
	ContainerCount     int                    `json:"container_count,omitempty"`
	ContainerType      string                 `json:"container_type,omitempty"`
	Pieces             int                    `json:"pieces,omitempty"`
	GrossWeightKg      float64                `json:"gross_weight_kg,omitempty"`
	ChargeableWeightKg float64                `json:"chargeable_weight_kg,omitempty"`
	VolumeCbm          float64                `json:"volume_cbm,omitempty"`
	Metadata           map[string]interface{} `json:"metadata,omitempty"`
}

// FreightListResponse 运单分页列表
type FreightListResponse struct {
	Data     []FreightShipment `json:"data"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
	Total    int64             `json:"total"`
}

// FreightCancelResult 取消运单响应
type FreightCancelResult struct {
	Status string `json:"status"`
}

// FreightClient 海运/空运追踪客户端
type FreightClient struct {
	client *Client
}

func NewFreightClient(c *Client) *FreightClient {
	return &FreightClient{client: c}
}

func (c *FreightClient) List(params FreightListParams) (*FreightListResponse, error) {
	query := map[string]interface{}{}
	if params.Page > 0 {
		query["page"] = params.Page
	}
	if params.PageSize > 0 {
		query["page_size"] = params.PageSize
	}
	if params.Mode != "" {
		query["mode"] = string(params.Mode)
	}
	if params.Status != "" {
		query["status"] = string(params.Status)
	}
	if params.Keyword != "" {
		query["keyword"] = params.Keyword
	}
	path := "/api/v1/shipment/freight/list" + buildQueryString(query)
	resp, err := c.client.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		Code int                 `json:"code"`
		Data FreightListResponse `json:"data"`
	}
	if err := decodeResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result.Data, nil
}

func (c *FreightClient) Get(id string) (*FreightDetail, error) {
	path := "/api/v1/shipment/freight/detail" + buildQueryString(map[string]interface{}{"id": id})
	resp, err := c.client.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		Code int           `json:"code"`
		Data FreightDetail `json:"data"`
	}
	if err := decodeResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result.Data, nil
}

func (c *FreightClient) Create(params CreateFreightParams) (*FreightShipment, error) {
	resp, err := c.client.doRequest("POST", "/api/v1/shipment/freight/create", params)
	if err != nil {
		return nil, err
	}
	var result struct {
		Code int             `json:"code"`
		Data FreightShipment `json:"data"`
	}
	if err := decodeResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result.Data, nil
}

func (c *FreightClient) Cancel(id string) (*FreightCancelResult, error) {
	resp, err := c.client.doRequest("POST", "/api/v1/shipment/freight/cancel", map[string]interface{}{"id": id})
	if err != nil {
		return nil, err
	}
	var result struct {
		Code int                 `json:"code"`
		Data FreightCancelResult `json:"data"`
	}
	if err := decodeResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result.Data, nil
}

func (c *FreightClient) Events(id string) ([]FreightEvent, error) {
	path := "/api/v1/shipment/freight/events" + buildQueryString(map[string]interface{}{"id": id})
	resp, err := c.client.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		Code int            `json:"code"`
		Data []FreightEvent `json:"data"`
	}
	if err := decodeResponse(resp, &result); err != nil {
		return nil, err
	}
	return result.Data, nil
}
