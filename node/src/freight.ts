import { HttpClient } from './http-client';
import type { ShipzyConfig } from './http-client';
import type { ApiResult } from './index';

// ============ Types ============

// 海运 / 空运运输方式
export type FreightMode = 'ocean' | 'air';

// 运单主状态白名单
export type FreightStatus =
    | 'created'
    | 'booked'
    | 'in_transit'
    | 'arrived'
    | 'delivered'
    | 'exception'
    | 'cancelled';

export interface FreightShipment {
    id: string;
    merchant_id: string;
    mode: FreightMode;
    carrier_code: string;
    carrier_name: string;
    booking_no: string;
    master_doc_no: string;
    house_doc_no: string;
    origin_code: string;
    destination_code: string;
    origin_name: string;
    destination_name: string;
    vessel_or_flight: string;
    voyage_no: string;
    etd?: string | null;
    eta?: string | null;
    atd?: string | null;
    ata?: string | null;
    status: FreightStatus;
    incoterms: string;
    container_count: number;
    container_type: string;
    pieces: number;
    gross_weight_kg: number;
    chargeable_weight_kg: number;
    volume_cbm: number;
    metadata: string;
    created_at: string;
    updated_at: string;
}

export interface FreightEvent {
    id: string;
    freight_id: string;
    carrier_event_code: string;
    canonical_state: string;
    location_code: string;
    location_name: string;
    occurred_at: string;
    source: string;
    raw_payload: string;
    created_at: string;
    updated_at: string;
}

export interface FreightDetail {
    freight: FreightShipment;
    events: FreightEvent[];
}

export interface FreightListParams {
    page?: number;
    pageSize?: number;
    mode?: FreightMode;
    status?: FreightStatus;
    keyword?: string;
}

export interface FreightListResponse {
    data: FreightShipment[];
    page: number;
    page_size: number;
    total: number;
}

export interface CreateFreightParams {
    mode: FreightMode;
    carrier_code?: string;
    carrier_name?: string;
    booking_no?: string;
    master_doc_no: string;
    house_doc_no?: string;
    origin_code?: string;
    destination_code?: string;
    origin_name?: string;
    destination_name?: string;
    vessel_or_flight?: string;
    voyage_no?: string;
    etd?: string;
    eta?: string;
    atd?: string;
    ata?: string;
    status?: FreightStatus;
    incoterms?: string;
    container_count?: number;
    container_type?: string;
    pieces?: number;
    gross_weight_kg?: number;
    chargeable_weight_kg?: number;
    volume_cbm?: number;
    metadata?: Record<string, unknown>;
}

export interface FreightCancelResult {
    status: string;
}

// ============ Client ============

export class FreightClient extends HttpClient {
    async list(params: FreightListParams = {}): Promise<ApiResult<FreightListResponse>> {
        const q = this.buildQuery({
            page: params.page,
            page_size: params.pageSize,
            mode: params.mode,
            status: params.status,
            keyword: params.keyword,
        });
        return this.request(`/api/v1/shipment/freight/list${q}`);
    }

    async get(id: string): Promise<ApiResult<FreightDetail>> {
        const q = this.buildQuery({ id });
        return this.request(`/api/v1/shipment/freight/detail${q}`);
    }

    async create(params: CreateFreightParams): Promise<ApiResult<FreightShipment>> {
        return this.request('/api/v1/shipment/freight/create', 'POST', params);
    }

    async cancel(id: string): Promise<ApiResult<FreightCancelResult>> {
        return this.request('/api/v1/shipment/freight/cancel', 'POST', { id });
    }

    async events(id: string): Promise<ApiResult<FreightEvent[]>> {
        const q = this.buildQuery({ id });
        return this.request(`/api/v1/shipment/freight/events${q}`);
    }
}

// 契约文档中以 FreightModule 指代该子模块，保留同义导出
export { FreightClient as FreightModule };
