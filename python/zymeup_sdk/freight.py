"""Zymeup Python SDK - Freight Tracking Client"""
from typing import Optional, Dict, Any


class FreightClient:
    """Ocean / air freight tracking client

    Change: freight-tracking-phase1 — 海运/空运追踪 Phase 1 商户端点。
    响应遵循现有 ``{code, data, error}`` 结构，方法直接透传响应体。
    """

    def __init__(self, client):
        self._client = client

    def create(self, data: Dict[str, Any]) -> Dict[str, Any]:
        """Create an ocean / air freight shipment"""
        return self._client.request("POST", "/api/v1/shipment/freight/create", json=data)

    def list(
        self,
        page: int = 1,
        page_size: int = 20,
        mode: Optional[str] = None,
        status: Optional[str] = None,
        keyword: Optional[str] = None,
    ) -> Dict[str, Any]:
        """List freight shipments with optional mode/status/keyword filters"""
        params: Dict[str, Any] = {"page": page, "page_size": page_size}
        if mode:
            params["mode"] = mode
        if status:
            params["status"] = status
        if keyword:
            params["keyword"] = keyword
        return self._client.request("GET", "/api/v1/shipment/freight/list", params=params)

    def get(self, freight_id: str) -> Dict[str, Any]:
        """Get freight detail (shipment + event timeline)"""
        return self._client.request(
            "GET", "/api/v1/shipment/freight/detail", params={"id": freight_id}
        )

    def cancel(self, freight_id: str) -> Dict[str, Any]:
        """Cancel a freight shipment"""
        return self._client.request(
            "POST", "/api/v1/shipment/freight/cancel", json={"id": freight_id}
        )

    def events(self, freight_id: str) -> Dict[str, Any]:
        """List tracking events for a freight shipment"""
        return self._client.request(
            "GET", "/api/v1/shipment/freight/events", params={"id": freight_id}
        )
