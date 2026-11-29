"""Zymeup Python SDK - Battery Passport Client

Change: compliance-battery-followups-closure

电池数字护照（EU 2023/1542）。payload 透传，不为 Annex XIII 71 项写死类型。
角色（manufacturer/importer/distributor）由后端按租户类型推导。
"""
from typing import Any, Dict, List, Optional


class BatteryPassportClient:
    """Battery Passport client"""

    def __init__(self, client):
        self._client = client

    # ---- Models ----

    def list_models(self, category: Optional[str] = None) -> Any:
        params = {"category": category} if category else None
        return self._client.request("GET", "/api/v1/battery-passport/models", params=params)

    def create_model(self, data: Dict[str, Any]) -> Any:
        return self._client.request("POST", "/api/v1/battery-passport/models", json=data)

    # ---- Units ----

    def list_units(self, category: Optional[str] = None) -> Any:
        params = {"category": category} if category else None
        return self._client.request("GET", "/api/v1/battery-passport/units", params=params)

    def create_unit(self, data: Dict[str, Any]) -> Any:
        return self._client.request("POST", "/api/v1/battery-passport/units", json=data)

    def get_unit(self, ubi: str) -> Any:
        return self._client.request("GET", f"/api/v1/battery-passport/units/{ubi}")

    # ---- DPP records ----

    def submit_record(self, ubi: str, data: Dict[str, Any]) -> Any:
        return self._client.request("POST", f"/api/v1/battery-passport/units/{ubi}/records", json=data)

    # ---- Registry ----

    def register(self, ubi: str, data: Dict[str, Any]) -> Any:
        return self._client.request("POST", f"/api/v1/battery-passport/units/{ubi}/register", json=data)

    # ---- Lifecycle events ----

    def list_events(self, ubi: str) -> Any:
        return self._client.request("GET", f"/api/v1/battery-passport/units/{ubi}/events")

    def create_event(self, ubi: str, data: Dict[str, Any]) -> Any:
        return self._client.request("POST", f"/api/v1/battery-passport/units/{ubi}/events", json=data)

    # ---- Field definitions ----

    def list_field_definitions(self, category: str) -> List[Dict[str, Any]]:
        return self._client.request(
            "GET", "/api/v1/battery-passport/field-definitions", params={"category": category}
        )

    # ---- Attachments（multipart）----

    def upload_attachment(self, ubi: str, file, field_key: Optional[str] = None) -> Any:
        data = {"field_key": field_key} if field_key else None
        return self._client.request(
            "POST",
            f"/api/v1/battery-passport/units/{ubi}/attachments",
            files={"file": file},
            data=data,
        )
