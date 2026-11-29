// Battery Passport（电池数字护照，EU 2023/1542）客户端。
// Change: compliance-battery-followups-closure
//
// 角色：manufacturer（型号/单体/记录/注册）、importer（注册/事件/附件）、
// distributor（只读核验）。角色由后端按租户类型推导，SDK 无需额外参数。
// payload 使用动态 map，不为 Annex XIII 71 项写死类型。
import { HttpClient } from './http-client';
import type { ApiResult } from './index';

// ============ Types ============

export interface BatteryModel {
    model_code: string;
    category: 'industrial' | 'ev' | 'lmt';
    name?: string;
    capacity_kwh?: number;
    chemistry?: string;
}

export interface BatteryUnit {
    model_id: string;
    serial_no?: string;
    production_date?: string;
    owner_type?: string;
    owner_id?: string;
}

export interface DppRecord {
    unit_id: string;
    category: string;
    visibility: 'public' | 'restricted' | 'confidential';
    payload: Record<string, unknown>;
}

export interface BpFieldDefinition {
    key: string;
    label: string;
    kind: string;
    visibility: string;
    applies_to?: string;
    annex_ref?: number;
    is_required: boolean;
    display_order: number;
}

export interface BpFieldGroup {
    group: string;
    title: string;
    points: BpFieldDefinition[];
}

export interface BpFieldDefinitionResponse {
    category: string;
    total: number;
    groups: BpFieldGroup[];
}

export interface BpAttachmentResult {
    media_id: string;
    url: string;
    content_hash: string;
    size_bytes: number;
    deduped: boolean;
    field_key: string;
}

export interface LifecycleEvent {
    event_type: string;
    description?: string;
    occurred_at?: string;
}

// ============ Client ============

export class BatteryPassportClient extends HttpClient {
    // ---- Models（manufacturer）----

    async listModels(category?: string): Promise<ApiResult<BatteryModel[]>> {
        const q = this.buildQuery({ category });
        return this.request(`/api/v1/battery-passport/models${q}`);
    }

    async createModel(data: BatteryModel): Promise<ApiResult<BatteryModel>> {
        return this.request('/api/v1/battery-passport/models', 'POST', data);
    }

    // ---- Units（manufacturer）----

    async listUnits(category?: string): Promise<ApiResult<BatteryUnit[]>> {
        const q = this.buildQuery({ category });
        return this.request(`/api/v1/battery-passport/units${q}`);
    }

    async createUnit(data: BatteryUnit): Promise<ApiResult<BatteryUnit>> {
        return this.request('/api/v1/battery-passport/units', 'POST', data);
    }

    async getUnit(ubi: string): Promise<ApiResult<Record<string, unknown>>> {
        return this.request(`/api/v1/battery-passport/units/${encodeURIComponent(ubi)}`);
    }

    // ---- DPP records（manufacturer）----

    async submitRecord(
        ubi: string,
        data: { unit_id: string; category: string; visibility: string; payload: Record<string, unknown> },
    ): Promise<ApiResult<DppRecord>> {
        return this.request(`/api/v1/battery-passport/units/${encodeURIComponent(ubi)}/records`, 'POST', data);
    }

    // ---- Registry（manufacturer/importer）----

    async register(ubi: string, data: { unit_id: string; ubi?: string }): Promise<ApiResult<Record<string, unknown>>> {
        return this.request(`/api/v1/battery-passport/units/${encodeURIComponent(ubi)}/register`, 'POST', data);
    }

    // ---- Lifecycle events ----

    async listEvents(ubi: string): Promise<ApiResult<LifecycleEvent[]>> {
        return this.request(`/api/v1/battery-passport/units/${encodeURIComponent(ubi)}/events`);
    }

    async createEvent(ubi: string, data: LifecycleEvent): Promise<ApiResult<LifecycleEvent>> {
        return this.request(`/api/v1/battery-passport/units/${encodeURIComponent(ubi)}/events`, 'POST', data);
    }

    // ---- Field definitions ----

    async listFieldDefinitions(category: string): Promise<ApiResult<BpFieldDefinition[]>> {
        return this.request(`/api/v1/battery-passport/field-definitions?category=${encodeURIComponent(category)}`);
    }

    // ---- Attachments（manufacturer/importer，multipart）----

    async uploadAttachment(ubi: string, file: File, fieldKey?: string): Promise<ApiResult<BpAttachmentResult>> {
        const formData = new FormData();
        formData.append('file', file);
        if (fieldKey) formData.append('field_key', fieldKey);
        return this.request(
            `/api/v1/battery-passport/units/${encodeURIComponent(ubi)}/attachments`,
            'POST',
            formData,
            true,
        );
    }
}
