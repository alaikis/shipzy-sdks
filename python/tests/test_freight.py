from zymeup_sdk.freight import FreightClient


class FakeClient:
    def __init__(self):
        self.calls = []

    def request(self, method, path, **kwargs):
        self.calls.append((method, path, kwargs))
        return {"code": 0, "data": {}}


def test_create_posts_payload():
    fake = FakeClient()
    FreightClient(fake).create({"mode": "ocean", "master_doc_no": "BL-001"})

    method, path, kwargs = fake.calls[-1]
    assert method == "POST"
    assert path == "/api/v1/shipment/freight/create"
    assert kwargs["json"] == {"mode": "ocean", "master_doc_no": "BL-001"}


def test_list_maps_pagination_and_filters():
    fake = FakeClient()
    FreightClient(fake).list(
        page=2, page_size=50, mode="ocean", status="in_transit", keyword="ABC"
    )

    method, path, kwargs = fake.calls[-1]
    assert method == "GET"
    assert path == "/api/v1/shipment/freight/list"
    assert kwargs["params"] == {
        "page": 2,
        "page_size": 50,
        "mode": "ocean",
        "status": "in_transit",
        "keyword": "ABC",
    }


def test_get_uses_detail_endpoint():
    fake = FakeClient()
    FreightClient(fake).get("frt-1")

    method, path, kwargs = fake.calls[-1]
    assert method == "GET"
    assert path == "/api/v1/shipment/freight/detail"
    assert kwargs["params"] == {"id": "frt-1"}


def test_cancel_posts_id():
    fake = FakeClient()
    FreightClient(fake).cancel("frt-1")

    method, path, kwargs = fake.calls[-1]
    assert method == "POST"
    assert path == "/api/v1/shipment/freight/cancel"
    assert kwargs["json"] == {"id": "frt-1"}


def test_events_uses_events_endpoint():
    fake = FakeClient()
    FreightClient(fake).events("frt-1")

    method, path, kwargs = fake.calls[-1]
    assert method == "GET"
    assert path == "/api/v1/shipment/freight/events"
    assert kwargs["params"] == {"id": "frt-1"}
