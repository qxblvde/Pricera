"""Run exclusively against the disposable pricera-check Compose project."""
import json
import subprocess
import time
import urllib.request
import urllib.error
import uuid

compose = ["docker", "compose", "-p", "pricera-check"]


def docker(*args):
    return subprocess.check_output(compose + list(args), text=True).strip()


def sql(query):
    return docker("exec", "-T", "postgres", "psql", "-U", "pricera", "-Atc", query)


def eventually(predicate, timeout=90):
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        if predicate():
            return
        time.sleep(1)
    raise RuntimeError(f"condition failed after {timeout}s")


def api(path, body=None, method=None):
    req = urllib.request.Request("http://127.0.0.1:8080/api/" + path,
                                 None if body is None else json.dumps(body).encode(),
                                 {"Authorization": "Bearer " + token, "Content-Type": "application/json"},
                                 method=method)
    with urllib.request.urlopen(req, timeout=10) as resp:
        return json.load(resp) if resp.status != 204 else None


def ready():
    try:
        with urllib.request.urlopen("http://127.0.0.1:8080/health/ready", timeout=3) as resp:
            return resp.status == 200
    except urllib.error.HTTPError as e:
        if e.code != 503:
            raise
        return False


if not docker("port", "api", "8080").endswith(":8080") or not ready():
    raise RuntimeError("expected healthy pricera-check on port 8080")
with urllib.request.urlopen("http://localhost:8088/realms/pricera/protocol/openid-connect/token",
                            b"client_id=pricera-api&username=admin&password=admin&grant_type=password", timeout=10) as resp:
    token = json.load(resp)["access_token"]

product = api("products", dict(SKU=str(uuid.uuid4()), Name="fault", BasePrice=100, MinPrice=50, StockQuantity=20))
pid = str(uuid.UUID(product["ID"]))
path = "products/" + pid
rule = api("rules", dict(Name="fault", Type="CampaignDiscount", Percentage=1, Priority=50, Active=False))
try:
    assert rule["ID"] in [r["ID"] for r in api("rules")]
    rule["Percentage"] = 2
    assert float(api("rules/" + rule["ID"], rule, "PUT")["Percentage"]) == 2
finally:
    api("rules/" + rule["ID"], method="DELETE")
print("rules CRUD OK")
try:
    docker("stop", "redis")
    assert api(path)["ID"] == pid
finally:
    docker("start", "redis")
print("Redis fallback OK")
try:
    docker("stop", "redpanda")
    assert float(api(path + "/recalculate", {})["CurrentPrice"]) == 93
    assert len(api(path + "/history")) == 1
    eventually(lambda: sql(f"SELECT count(*) FROM outbox_messages WHERE payload->>'productId'='{pid}' AND processed_at IS NULL AND attempts>0") == "1")
finally:
    docker("start", "redpanda")
eventually(lambda: sql(f"SELECT count(*) FROM price_projection p JOIN outbox_messages o ON o.payload->>'productId'=p.product_id::text JOIN processed_events e ON e.event_id=o.id WHERE p.product_id='{pid}' AND p.price=93 AND p.revision=1 AND o.processed_at IS NOT NULL") == "1")
print("Kafka retry, delivery, deduplication marker and price projection OK")
try:
    docker("stop", "postgres")
    assert not ready()
finally:
    docker("start", "postgres")
eventually(ready)
assert len(api(path + "/history")) == 1
print("PostgreSQL readiness and recovery OK")

# Reject this product only. The deduplication marker must roll back with the projection.
target = api("products", dict(SKU=str(uuid.uuid4()), Name="retry", BasePrice=100, MinPrice=50, StockQuantity=20))
pid = str(uuid.UUID(target["ID"]))
constraint = "fault_" + pid.replace("-", "")
sql(f"ALTER TABLE price_projection ADD CONSTRAINT {constraint} CHECK (product_id <> '{pid}') NOT VALID")
try:
    api("products/" + pid + "/recalculate", {})
    eventually(lambda: constraint in docker("logs", "--tail=50", "api"))
    assert sql(f"SELECT count(*) FROM processed_events e JOIN outbox_messages o ON o.id=e.event_id WHERE o.payload->>'productId'='{pid}'") == "0"
finally:
    sql(f"ALTER TABLE price_projection DROP CONSTRAINT {constraint}")
eventually(lambda: sql(f"SELECT count(*) FROM price_projection WHERE product_id='{pid}' AND price=93") == "1")
print("consumer rollback and retry OK")

# Hold the first revision in backoff. A second worker may claim other products only.
pid = str(uuid.uuid4())
# Insert two pending revisions atomically, simulating a previous producer with a retry scheduled.
sql(f"""INSERT INTO outbox_messages(id,event_type,payload,occurred_at,next_attempt_at)
SELECT id,'price.changed.v1',jsonb_build_object('eventId',id,'productId','{pid}','revision',n,'newPrice',100-n),
now(),CASE WHEN n=1 THEN now()+interval '1 minute' ELSE now() END
FROM (SELECT n,gen_random_uuid() id FROM generate_series(1,2) n) events""")
try:
    time.sleep(2)
    assert sql(f"SELECT count(*) FROM outbox_messages WHERE payload->>'productId'='{pid}' AND (processed_at IS NOT NULL OR claimed_at IS NOT NULL)") == "0"
finally:
    sql(f"UPDATE outbox_messages SET next_attempt_at=now() WHERE payload->>'productId'='{pid}'")
eventually(lambda: sql(f"SELECT count(*) FROM price_projection WHERE product_id='{pid}' AND revision=2 AND price=98") == "1")
assert sql(f"SELECT array_agg(payload->>'revision' ORDER BY processed_at) FROM outbox_messages WHERE payload->>'productId'='{pid}'") == "{1,2}"
print("outbox per-product retry ordering OK")
