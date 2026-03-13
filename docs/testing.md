kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ curl -s -X POST http://localhost:8081/api/v1/auth/login -H "Content-Type: application/json" -H "X-Tenant: acme" -d '{"email":"kelly@acme.com","password":"KellyNewPass99#"}' | jq
{
  "success": true,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMzRjYjhlOGUtOWE3Ny00NjdjLWFlYmEtODY2YzU0ODU4NzljIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJzdXBlcl9hZG1pbiIsImV4cCI6MTc3MjMwNjE3MSwiaWF0IjoxNzcyMjYyOTcxfQ.Wuw2zTX8osZUK_bSHAhfcTDor7VRaTjP669GQ78B5L4",
    "expires_in": 43200,
    "user": {
      "id": "34cb8e8e-9a77-467c-aeba-866c5485879c",
      "name": "Kelly",
      "email": "kelly@acme.com",
      "role": "super_admin",
      "must_change_credential": false,
      "is_active": true,
      "last_login_at": "2026-02-27T18:12:56.500656Z",
      "created_at": "2026-02-27T17:47:50.230075Z",
      "updated_at": "2026-02-27T18:12:56.500656Z"
    }
  }
}
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ curl -s -X POST http://localhost:8081/api/v1/stations/a6c84d58-d72d-4051-88cf-70e4a562db82/pumps -H "Content-Type: application/json" -H "X-Tenant: acme" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMzRjYjhlOGUtOWE3Ny00NjdjLWFlYmEtODY2YzU0ODU4NzljIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJzdXBlcl9hZG1pbiIsImV4cCI6MTc3MjMwNjE3MSwiaWF0IjoxNzcyMjYyOTcxfQ.Wuw2zTX8osZUK_bSHAhfcTDor7VRaTjP669GQ78B5L4" -d '{"name":"Pumb 1"}' | jq
{
  "success": false,
  "error": "station_id is required"
}
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ curl -s -X POST http://localhost:8081/api/v1/stations/a6c84d58-d72d-4051-88cf-70e4a562db82/pumps -H "Content-Type: application/json" -H "X-Tenant: acme" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMzRjYjhlOGUtOWE3Ny00NjdjLWFlYmEtODY2YzU0ODU4NzljIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJzdXBlcl9hZG1pbiIsImV4cCI6MTc3MjMwNjE3MSwiaWF0IjoxNzcyMjYyOTcxfQ.Wuw2zTX8osZUK_bSHAhfcTDor7VRaTjP669GQ78B5L4" -d '{"station_id":"a6c84d58-d72d-4051-88cf-70e4a562db82","name":"Pumb 1"}' | jq
{
  "success": true,
  "data": {
    "id": "d54c6469-5de4-4a75-afc0-b7871f2066b2",
    "station_id": "a6c84d58-d72d-4051-88cf-70e4a562db82",
    "name": "Pumb 1",
    "is_active": true,
    "created_at": "2026-02-28T07:27:44.949736Z",
    "updated_at": "2026-02-28T07:27:44.949736Z"
  }
}
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ curl -s -X POST http://localhost:8081/api/v1/pumps/d54c6469-5de4-4a75-afc0-b7871f2066b2/nozzles -H "Content-Type: application/json" -H "X-Tenant: acme" -
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ curl -s -X POST http://localhost:8081/api/v1/pumps/d54c6469-5de4-4a75-afc0-b7871f2066b2/nozzles -H "Content-Type: application/json" -H "X-Tenant: acme" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMzRjYjhlOGUtOWE3Ny00NjdjLWFlYmEtODY2YzU0ODU4NzljIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJzdXBlcl9hZG1pbiIsImV4cCI6MTc3MjMwNjE3MSwiaWF0IjoxNzcyMjYyOTcxfQ.Wuw2zTX8osZUK_bSHAhfcTDor7VRaTjP669GQ78B5L4" -d '{"label":"N1","fuel_product":"PMS"}' | jq
{
  "success": false,
  "error": "pump_id is required"
}
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ curl -s -X POST http://localhost:8081/api/v1/pumps/d54c6469-5de4-4a75-afc0-b7871f2066b2/nozzles -H "Content-Type: application/json" -H "X-Tenant: acme" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMzRjYjhlOGUtOWE3Ny00NjdjLWFlYmEtODY2YzU0ODU4NzljIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJzdXBlcl9hZG1pbiIsImV4cCI6MTc3MjMwNjE3MSwiaWF0IjoxNzcyMjYyOTcxfQ.Wuw2zTX8osZUK_bSHAhfcTDor7VRaTjP669GQ78B5L4" -d '{"pump_id":"d54c6469-5de4-4a75-afc0-b7871f2066b2","label":"N1","fuel_product":"PMS"}' | jq
{
  "success": true,
  "data": {
    "id": "164434d8-c884-4e2c-8ae3-de6863825605",
    "pump_id": "d54c6469-5de4-4a75-afc0-b7871f2066b2",
    "label": "N1",
    "fuel_product": "PMS",
    "source": "manual",
    "is_active": true,
    "created_at": "2026-02-28T07:36:34.290338Z",
    "updated_at": "2026-02-28T07:36:34.290338Z"
  }
}
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ curl -s -X POST http://localhost:8081/api/v1/pricing -H "Content-Type: application/json" -H "X-Tenant: acme" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMzRjYjhlOGUtOWE3Ny00NjdjLWFlYmEtODY2YzU0ODU4NzljIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJzdXBlcl9hZG1pbiIsImV4
cCI6MTc3MjMwNjE3MSwiaWF0IjoxNzcyMjYyOTcxfQ.Wuw2zTX8osZUK_bSHAhfcTDor7VRaTjP669GQ78B5L4" -d '{"station_id":"a6c84d58-d72d-4051-88cf-70e4a562db82","fuel_product":"PMS","pric
e":218.50,"notes":"Opening price"}' | jq
{
  "success": true,
  "data": {
    "id": "be0003bc-28d9-4f8b-9e90-ad1d53a8dce2",
    "station_id": "a6c84d58-d72d-4051-88cf-70e4a562db82",
    "fuel_product": "PMS",
    "price": 218.5,
    "effective_at": "2026-02-28T07:45:34.677375Z",
    "set_by": "34cb8e8e-9a77-467c-aeba-866c5485879c",
    "approved_by": "34cb8e8e-9a77-467c-aeba-866c5485879c",
    "status": "active",
    "notes": "Opening price",
    "created_at": "2026-02-28T07:45:34.677375Z"
  }
}
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ curl -s -X POST http://localhost:8081/api/v1/auth/pin-login -H "Content-Type: application/json" -H "X-Tenant: acme" -d '{"employee_id":"EMP001","pin":"1234","station_id":"a6c84d58-d72d-4051-88cf-70e4a562db82"}' | jq
{
  "success": true,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiOTc1MmM2YjMtYTJlNy00Mzk2LThhY2ItYzRhOWY0YzQ5ZjEzIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJjYXNoaWVyIiwic3RhdGlvbl9pZCI6ImE2Yzg0ZDU4LWQ3MmQtNDA1MS04OGNmLTcwZTRhNTYyZGI4MiIsImV4cCI6MTc3MjMwODA3MiwiaWF0IjoxNzcyMjY0ODcyfQ.LxOGv8QsgAWhB5aT-ggAjtUgPoPpO85Rf5QLaCCumJY",
    "expires_in": 43200,
    "user": {
      "id": "9752c6b3-a2e7-4396-8acb-c4a9f4c49f13",
      "employee_id": "EMP001",
      "name": "John Cashier",
      "role": "cashier",
      "must_change_credential": true,
      "is_active": true,
      "last_login_at": "2026-02-27T18:53:45.315624Z",
      "created_at": "2026-02-27T18:49:12.213073Z",
      "updated_at": "2026-02-27T18:53:45.315624Z",
      "stations": [
        "a6c84d58-d72d-4051-88cf-70e4a562db82"
      ]
    }
  }
}
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ curl -s -X POST http://localhost:8081/api/v1/shifts -H "Content-Type: application/json" -H "X-Tenant: acme" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiOTc1MmM2YjMtYTJlNy00Mzk2LThhY2ItYzRhOWY0YzQ5ZjEzIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJjYXNoaWVyIiwic3RhdGlvbl9pZCI6ImE2Yzg0ZDU4LWQ3MmQtNDA1MS04OGNmLTcwZTRhNTYyZGI4MiIsImV4cCI6MTc3MjMwODA3MiwiaWF0IjoxNzcyMjY0ODcyfQ.LxOGv8QsgAWhB5aT-ggAjtUgPoPpO85Rf5QLaCCumJY" -d '{"opening_cash":5000,"notes":"Morning shift"}' | jq
{
  "success": true,
  "data": {
    "id": "155c0c19-42db-4b4a-bf12-cb937840e231",
    "station_id": "a6c84d58-d72d-4051-88cf-70e4a562db82",
    "cashier_id": "9752c6b3-a2e7-4396-8acb-c4a9f4c49f13",
    "status": "open",
    "opened_at": "2026-02-28T07:57:30.646615Z",
    "opening_cash": 5000,
    "notes": "Morning shift",
    "created_at": "2026-02-28T07:57:30.646615Z",
    "updated_at": "2026-02-28T07:57:30.646615Z"
  }
}
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ curl -s -X POST http://localhost:8081/api/v1/pumps/d54c6469-5de4-4a75-afc0-b7871f2066b2/readings -H "Content-Type: applicatio
n/json" -H "X-Tenant: acme" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiOTc1MmM2YjMtYTJlNy00Mzk2LThhY2ItYzRhOWY0YzQ5ZjEzIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJjYXNoaWVyIiwic3RhdGlvbl9pZCI6ImE2Yzg0ZDU4LWQ3MmQtNDA1MS04OGNmLTcwZTRhNTYyZGI4MiIsImV4cCI6MTc3MjMwODA3MiwiaWF0IjoxNzcyMjY0ODcyfQ.LxOGv8QsgAWhB5aT-ggAjtUgPoPpO85Rf5QLaCCumJY" -d '{"nozzle_id":"164434d8-c884-4e2c-8ae3-de6863825605","shift_id":"155c0c19-42db-4b4a-bf12-cb937840e231","reading_type":"opening","meter_value":1
0500.00,"source":"manual"}' | jq
{
  "success": true,
  "data": {
    "id": "c334c369-7f5d-4d80-b982-17651b08cfab",
    "nozzle_id": "164434d8-c884-4e2c-8ae3-de6863825605",
    "shift_id": "155c0c19-42db-4b4a-bf12-cb937840e231",
    "reading_type": "opening",
    "meter_value": 10500,
    "recorded_by": "9752c6b3-a2e7-4396-8acb-c4a9f4c49f13",
    "recorded_at": "2026-02-28T08:03:04.356546Z",
    "created_at": "2026-02-28T08:03:04.356546Z"
  }
}
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ # Create tank (station comes from cashier JWT)
curl -s -X POST http://localhost:8081/api/v1/stock/tanks -H "Content-Type: application/json" -H "X-Tenant: acme" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiOTc1MmM2YjMtYTJlNy00Mzk2LThhY2ItYzRhOWY0YzQ5ZjEzIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJjYXNoaWVyIiwic3RhdGlvbl9pZCI6ImE2Yzg0ZDU4LWQ3MmQtNDA1MS04OGNmLTcwZTRhNTYyZGI4MiIsImV4cCI6MTc3MjMwODA3MiwiaWF0IjoxNzcyMjY0ODcyfQ.LxOGv8QsgAWhB5aT-ggAjtUgPoPpO85Rf5QLaCCumJY" -d '{"name":"Tank 1","fuel_product":"PMS","capacity_litres":30000}' | jq
{
  "success": true,
  "data": {
    "id": "d2aacfa9-14f6-41cf-a6cb-06774347e452",
    "station_id": "a6c84d58-d72d-4051-88cf-70e4a562db82",
    "name": "Tank 1",
    "fuel_product": "PMS",
    "capacity_litres": 30000,
    "is_active": true,
    "created_at": "2026-02-28T08:07:55.064367Z",
    "updated_at": "2026-02-28T08:07:55.064367Z"
  }
}
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ # Record opening dip
curl -s -X POST http://localhost:8081/api/v1/stock/dips -H "Content-Type: application/json" -H "X-Tenant: acme" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiOTc1MmM2YjMtYTJlNy00Mzk2LThhY2ItYzRhOWY0YzQ5ZjEzIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJjYXNoaWVyIiwic3RhdGlvbl9pZCI6ImE2Yzg0ZDU4LWQ3MmQtNDA1MS04OGNmLTcwZTRhNTYyZGI4MiIsImV4cCI6MTc3MjMwODA3MiwiaWF0IjoxNzcyMjY0ODcyfQ.LxOGv8QsgAWhB5aT-ggAjtUgPoPpO85Rf5QLaCCumJY" -d '{"tank_id":""d2aacfa9-14f6-41cf-a6cb-06774347e452","dip_cm":180,"volume_litres":18500}' | jq
{
  "success": false,
  "error": "invalid request body"
}
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ curl -s -X POST http://localhost:8081/api/v1/stock/dips -H "Content-Type: application/json" -H "X-Tenant: acme" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiOTc1MmM2YjMtYTJlNy00Mzk2LThhY2ItYzRhOWY0YzQ5ZjEzIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJjYXNoaWVyIiwic3RhdGlvbl9pZCI6ImE2Yzg0ZDU4LWQ3MmQtNDA1MS04OGNmLTcwZTRhNTYyZGI4MiIsImV4cCI6MTc3MjMwODA3MiwiaWF0IjoxNzcyMjY0ODcyfQ.LxOGv8QsgAWhB5aT-ggAjtUgPoPpO85Rf5QLaCCumJY" -d '{"tank_id":"d2aacfa9-14f6-41cf-a6cb-06774347e452","dip_cm":180,"volume_litres":18500}' | jq
{
  "success": true,
  "data": {
    "id": "071cf849-9d6e-4882-a7f6-fe54f3a10131",
    "tank_id": "d2aacfa9-14f6-41cf-a6cb-06774347e452",
    "dip_cm": 180,
    "volume_litres": 18500,
    "recorded_by": "9752c6b3-a2e7-4396-8acb-c4a9f4c49f13",
    "recorded_at": "2026-02-28T08:12:28.785667Z",
    "created_at": "2026-02-28T08:12:28.785667Z"
  }
}
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ curl -s -X POST http://localhost:8081/api/v1/pos/sales -H "Content-Type: application/json" -H "X-Tenant: acme" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiOTc1MmM2YjMtYTJlNy00Mzk2LThhY2ItYzRhOWY0YzQ5ZjEzIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJjYXNoaWVyIiwic3RhdGlvbl9pZCI6ImE2Yzg0ZDU4LWQ3MmQtNDA1MS04OGNmLTcwZTRhNTYyZGI4MiIsImV4cCI6MTc3MjMwODA3MiwiaWF0IjoxNzcyMjY0ODcyfQ.LxOGv8QsgAWhB5aT-ggAjtUgPoPpO85Rf5QLaCCumJY" -d '{"shift_id":"155c0c19-42db-4b4a-bf12-cb937840e231","nozzle_id":"164434d8-c884-4e2c-8ae3-de6863825605","fuel_product":"PMS","quantity_litres":20.5,"unit_price":218.50,"payment_method":"cash"}' | jq
{
  "success": true,
  "data": {
    "id": "78896bdb-1fb0-4ca9-b751-2f5c86ba740f",
    "receipt_number": "RCP-000001",
    "shift_id": "155c0c19-42db-4b4a-bf12-cb937840e231",
    "nozzle_id": "164434d8-c884-4e2c-8ae3-de6863825605",
    "cashier_id": "9752c6b3-a2e7-4396-8acb-c4a9f4c49f13",
    "fuel_product": "PMS",
    "quantity_litres": 20.5,
    "unit_price": 218.5,
    "total_amount": 4479.25,
    "payment_method": "cash",
    "status": "completed",
    "created_at": "2026-02-28T08:15:49.382797Z",
    "updated_at": "2026-02-28T08:15:49.382797Z"
  }
}
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ curl -s -X POST http://localhost:8081/api/v1/pumps/<PUMP_ID>/readings -H "Content-Type: application/json" -H "X-Tenant: acme" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiOTc1MmM2YjMtYTJlNy00Mzk2LThhY2ItYzRhOWY0YzQ5ZjEzIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJjYXNoaWVyIiwic3RhdGlvbl9pZCI6ImE2Yzg0ZDU4LWQ3MmQtNDA1MS04OGNmLTcwZTRhNTYyZGI4MiIsImV4cCI6MTc3MjMwODA3MiwiaWF0IjoxNzcyMjY0ODcyfQ.LxOGv8QsgAWhB5aT-ggAjtUgPoPpO85Rf5QLaCCumJY" -d
 '{"nozzle_id":"164434d8-c884-4e2c-8ae3-de6863825605","shift_id":"155c0c19-42db-4b4a-bf12-cb937840e231","reading_type":"closing","meter_value":10520.50,"source":"manual"}'
 | jq
-bash: PUMP_ID: No such file or directory
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ curl -s -X POST http://localhost:8081/api/v1/pumps/d54c6469-5de4-4a75-afc0-b7871f2066b2/readings -H "Content-Type: application/json" -H "X-Tenant: acme" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiOTc1MmM2YjMtYTJlNy00Mzk2LThhY2ItYzRhOWY0YzQ5ZjEzIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJjYXNoaWVyIiwic3RhdGlvbl9pZCI6ImE2Yzg0ZDU4LWQ3MmQtNDA1MS04OGNmLTcwZTRhNTYyZGI4MiIsImV4cCI6MTc3MjMwODA3MiwiaWF0IjoxNzcyMjY0ODcyfQ.LxOGv8QsgAWhB5aT-ggAjtUgPoPpO85Rf5QLaCCumJY" -d '{"nozzle_id":"164434d8-c884-4e2c-8ae3-de6863825605","shift_id":"155c0c19-42db-4b4a-bf12-cb937840e231","reading_type":"closing","meter_value":10520.50,"source":"manual"}' | jq    
{
  "success": true,
  "data": {
    "id": "0092bcd2-4d8d-4a1c-bde5-3b230a812193",
    "nozzle_id": "164434d8-c884-4e2c-8ae3-de6863825605",
    "shift_id": "155c0c19-42db-4b4a-bf12-cb937840e231",
    "reading_type": "closing",
    "meter_value": 10520.5,
    "recorded_by": "9752c6b3-a2e7-4396-8acb-c4a9f4c49f13",
    "recorded_at": "2026-02-28T08:25:16.122196Z",
    "created_at": "2026-02-28T08:25:16.122196Z"
  }
}
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$
curl -s -X POST http://localhost:8081/api/v1/shifts/<SHIFT_ID>/close -H "Content-Type: application/json" -H "X-Tenant: acme" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiOTc1MmM2YjMtYTJlNy00Mzk2LThhY2ItYzRhOWY0YzQ5ZjEzIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJjYXNoaWVyIiwic3RhdGlvbl9pZCI6ImE2Yzg0ZDU4LWQ3MmQtNDA1MS04OGNmLTcwZTRhNTYyZGI4MiIsImV4cCI6MTc3MjMwODA3MiwiaWF0IjoxNzcyMjY0ODcyfQ.LxOGv8QsgAWhB5aT-ggAjtUgPoPpO85Rf5QLaCCumJY" -d '{"closing_cash":9479.25,"notes":"End of morni
ng shift"}' | jq
-bash: SHIFT_ID: No such file or directory
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ curl -s -X POST http://localhost:8081/api/v1/shifts/155c0c19-42db-4b4a-bf12-cb937840e231/close -H "Content-Type: application/json" -H "X-Tenant: acme" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiOTc1MmM2YjMtYTJlNy00Mzk2LThhY2ItYzRhOWY0YzQ5ZjEzIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJjYXNoaWVyIiwic3RhdGlvbl9pZCI6ImE2Yzg0ZDU4LWQ3MmQtNDA1MS04OGNmLTcwZTRhNTYyZGI4MiIsImV4cCI6MTc3MjMwODA3MiwiaWF0IjoxNzcyMjY0ODcyfQ.LxOGv8QsgAWhB5aT-ggAjtUgPoPpO85Rf5QLaCCumJY" -d '{"closing_cash":9479.25,"notes":"End of morning shift"}' | jq
{
  "success": true,
  "data": {
    "id": "155c0c19-42db-4b4a-bf12-cb937840e231",
    "station_id": "a6c84d58-d72d-4051-88cf-70e4a562db82",
    "cashier_id": "9752c6b3-a2e7-4396-8acb-c4a9f4c49f13",
    "status": "closed",
    "opened_at": "2026-02-28T07:57:30.646615Z",
    "closed_at": "2026-02-28T08:29:26.261092Z",
    "opening_cash": 5000,
    "closing_cash": 9479.25,
    "notes": "End of morning shift",
    "created_at": "2026-02-28T07:57:30.646615Z",
    "updated_at": "2026-02-28T08:29:26.261092Z"
  }
}
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ curl -s -X POST http://localhost:8081/api/v1/shifts/155c0c19-42db-4b4a-bf12-cb937840e231/close -H "Content-Type: application/json" -H "X-Tenant: acme" -H "Authorization: Bcurl -s -X POST http://localhost:8081/api/v1/shifts/155c0c19-42db-4b4a-bf12-cb937840e231/close -H "Content-Type: application/json" -H "X-Tenant: acme" -H "Authorization: Bcurl -s -X POST http://localhost:8081/api/v1/shifts/155c0c19-42db-4b4a-bf12-cb937840e231/close -H "Content-Type: application/kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ # Shift report                                                                                                               kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ # Shift report
curl -s "http://localhost:8081/api/v1/reports/shifts/155c0c19-42db-4b4a-bf12-cb937840e231" -H "X-Tenant: acme" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMzRjYjhlOGUtOWE3Ny00NjdjLWFlYmEtODY2YzU0ODU4NzljIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJzdXBlcl9hZG1pbiIsImV4cCI6MTc3MjMwNjE3MSwiaWF0IjoxNzcyMjYyOTcxfQ.Wuw2zTX8osZUK_bSHAhfcTDor7VRaTjP669GQ78B5L4" | jq
                                                                                                                                                                           # Daily sales                                                                                                                                                              curl -s "http://localhost:8081/api/v1/reports/daily?date=2026-02-28" -H "X-Tenant: acme" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiOTc1MmM2YjMtYTJlNy00Mzk2LThhY2ItYzRhOWY0YzQ5ZjEzIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJjYXNoaWVyIiwic3RhdGlvbl9pZCI6ImE2Yzg0ZDU4LWQ3MmQtNDA1MS04OGNmLTcwZTRhNTYyZGI4MiIsImV4cCI6MTc3MjMwODA3MiwiaWF0IjoxNzcyMjY0ODcyfQ.LxOGv8QsgAWhB5aT-ggAjtUgPoPpO85Rf5QLaCCumJY" | jq                                                                                 
                                                                                                                                                                           # Wet stock summary                                                                                                                                                        curl -s "http://localhost:8081/api/v1/reports/stock" -H "X-Tenant: acme" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiOTc1MmM2YjMtYTJlNy00Mzk2LThhY2ItYzRhOWY0YzQ5ZjEzIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJjYXNoaWVyIiwic3RhdGlvbl9pZCI6ImE2Yzg0ZDU4LWQ3MmQtNDA1MS04OGNmLTcwZTRhNTYyZGI4MiIsImV4cCI6MTc3MjMwODA3MiwiaWF0IjoxNzcyMjY0ODcyfQ.LxOGv8QsgAWhB5aT-ggAjtUgPoPpO85Rf5QLaCCumJY" | jq
{
  "success": true,
  "data": {
    "shift_id": "155c0c19-42db-4b4a-bf12-cb937840e231",
    "station_id": "a6c84d58-d72d-4051-88cf-70e4a562db82",
    "cashier_id": "9752c6b3-a2e7-4396-8acb-c4a9f4c49f13",
    "opened_at": "2026-02-28T07:57:30.646615Z",
    "closed_at": "2026-02-28T08:29:26.261092Z",
    "status": "closed",
    "opening_cash": 5000,
    "closing_cash": 9479.25,
    "sales": [
      {
        "fuel_product": "PMS",
        "payment_method": "cash",
        "total_litres": 20.5,
        "total_amount": 4479.25,
        "transaction_count": 1
      }
    ],
    "drive_off_count": 0,
    "drive_off_litres": 0
  }
}
{
  "success": true,
  "data": {
    "data": [
      {
        "fuel_product": "PMS",
        "payment_method": "cash",
        "total_litres": 20.5,
        "total_amount": 4479.25,
        "transaction_count": 1
      }
    ],
    "date": "2026-02-28"
  }
}
{
  "success": true,
  "data": [
    {
      "tank_id": "d2aacfa9-14f6-41cf-a6cb-06774347e452",
      "tank_name": "Tank 1",
      "fuel_product": "PMS",
      "capacity_litres": 30000,
      "last_dip_litres": 18500,
      "last_dip_at": "2026-02-28T08:12:28.785667Z"
    }
  ]
}
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ curl -s -X POST http://localhost:8081/api/v1/stations/a6c84d58-d72d-4051-88cf-70e4a562db82/pumps -H "Content-Type: application/json" -H "X-Tenant: acme" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMzRjYjhlOGUtOWE3Ny00NjdjLWFlYmEtODY2YzU0ODU4NzljIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJzdXBlcl9hZG1pbiIsImV4cCI6MTc3MjMwNjE3MSwiaWF0IjoxNzcyMjYyOTcxfQ.Wuw2zTX8osZUK_bSHAhfcTDor7VRaTjP669GQ78B5L4" -d '{"name":"Pumb 2"}' | jq
{
  "success": false,
  "error": "station_id is required"
}
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ 

 ✔ Container fuel-erp-api       Started                                                                                                                                                                    2.4s
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ curl -s -X POST http://localhost:8081/api/v1/stations/a6c84d58-d72d-4051-88cf-70e4a562db82/pumps -H "Content-Type: application/json" -H "X-Tenant: acme" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMzRjYjhlOGUtOWE3Ny00NjdjLWFlYmEtODY2YzU0ODU4NzljIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJzdXBlcl9hZG1pbiIsImV4cCI6MTc3MjMwNjE3MSwiaWF0IjoxNzcyMjYyOTcxfQ.Wuw2zTX8osZUK_bSHAhfcTDor7VRaTjP669GQ78B5L4" -d '{"name":"Pumb 2"}' | jq
{
  "success": true,
  "data": {
    "id": "9b0e2d69-341a-4fcc-bb75-5b27ed175c73",
    "station_id": "a6c84d58-d72d-4051-88cf-70e4a562db82",
    "name": "Pumb 2",
    "is_active": true,
    "created_at": "2026-02-28T09:05:14.602036Z",
    "updated_at": "2026-02-28T09:05:14.602036Z"
  }
}
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$ curl -s -X POST http://localhost:8081/api/v1/pumps/d54c6469-5de4-4a75-afc0-b7871f2066b2/nozzles -H "Content-Type: application/json" -H "X-Tenant: acme" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMzRjYjhlOGUtOWE3Ny00NjdjLWFlYmEtODY2YzU0ODU4NzljIiwidGVuYW50X2lkIjoiYWNtZSIsInJvbGUiOiJzdXBlcl9hZG1pbiIsImV4cCI6MTc3MjMwNjE3MSwiaWF0IjoxNzcyMjYyOTcxfQ.Wuw2zTX8osZUK_bSHAhfcTDor7VRaTjP669GQ78B5L4" -d '{"label":"N2","fuel_product":"PMS"}' | jq
{
  "success": true,
  "data": {
    "id": "857e41b5-3879-4083-bcb3-dd8213d8c09c",
    "pump_id": "d54c6469-5de4-4a75-afc0-b7871f2066b2",
    "label": "N2",
    "fuel_product": "PMS",
    "source": "manual",
    "is_active": true,
    "created_at": "2026-02-28T09:05:39.823015Z",
    "updated_at": "2026-02-28T09:05:39.823015Z"
  }
}
kelly@DESKTOP-4FI8LU1:/mnt/c/systemc/fuelErp$

docker exec fuel-erp-postgres psql -U fuel_erp -d fuel_erp -c "SELECT id, name, email, role, is_active, password_hash IS NOT NULL as has_hash, must_change_credential FROM tenant_sherr.users LIMIT 5;" 2>&1

docker exec fuel-erp-postgres psql -U fuel_erp -d fuel_erp -c "
SET search_path TO tenant_sherr;
SELECT sp.id, sp.amount, sp.payment_method, sp.reference, sp.paid_at,
       si.invoice_number, si.total_amount, si.paid_amount, si.balance_due, si.status
FROM supplier_payments sp
JOIN supplier_invoices si ON si.id = sp.invoice_id
ORDER BY sp.paid_at DESC LIMIT 5;"

docker exec fuel-erp-postgres psql -U fuel_erp -d fuel_erp -c "
SET search_path TO tenant_sherr;
BEGIN;
-- Remove the wrong payment
DELETE FROM supplier_payments WHERE id = '7a03bc5d-f5f5-47b2-a8b8-ec6c8a52a820';
-- Reset the invoice back to unpaid
UPDATE supplier_invoices
SET paid_amount = 0, balance_due = 2640000.00, status = 'unpaid', updated_at = NOW()
WHERE invoice_number = 'INV001v';
COMMIT;
-- Verify
SELECT invoice_number, total_amount, paid_amount, balance_due, status FROM supplier_invoices WHERE invoice_number = 'INV001v';"

docker exec fuel-erp-postgres psql -U fuel_erp -d fuel_erp -c "
SET search_path TO tenant_sherr;
UPDATE supplier_invoices
SET paid_amount = 0, status = 'unpaid', updated_at = NOW()
WHERE invoice_number = 'INV001v';
SELECT invoice_number, total_amount, paid_amount, balance_due, status FROM supplier_invoices WHERE invoice_number = 'INV001v';"

==============migration inline sql
docker exec fuel-erp-postgres psql -U fuel_erp -d fuel_erp -c "
SET search_path TO tenant_acme;
ALTER TABLE shift_reconciliations
    ADD COLUMN IF NOT EXISTS mpesa_verified BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS card_verified  BOOLEAN NOT NULL DEFAULT false;
CREATE TABLE IF NOT EXISTS shift_center_reconciliations (
    id                 UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    reconciliation_id  UUID          NOT NULL REFERENCES shift_reconciliations(id) ON DELETE CASCADE,
    center_type        TEXT          NOT NULL,
    center_label       TEXT          NOT NULL,
    pump_id            UUID,
    assigned_user_id   UUID          REFERENCES users(id),
    assigned_user_name TEXT          NOT NULL DEFAULT '',
    expected_cash      NUMERIC(12,2) NOT NULL DEFAULT 0,
    actual_cash        NUMERIC(12,2) NOT NULL DEFAULT 0,
    variance           NUMERIC(12,2) NOT NULL DEFAULT 0,
    created_at         TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_scr_reconciliation ON shift_center_reconciliations(reconciliation_id);
CREATE TABLE IF NOT EXISTS shift_variance_resolutions (
    id                 UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    reconciliation_id  UUID          NOT NULL REFERENCES shift_reconciliations(id) ON DELETE CASCADE,
    center_recon_id    UUID          REFERENCES shift_center_reconciliations(id),
    center_label       TEXT          NOT NULL DEFAULT '',
    resolution_type    TEXT          NOT NULL CHECK (resolution_type IN ('employee_debit','company_writeoff','adjusted','iou')),
    amount             NUMERIC(12,2) NOT NULL,
    assigned_user_id   UUID          REFERENCES users(id),
    resolved_by        UUID          NOT NULL REFERENCES users(id),
    notes              TEXT,
    created_at         TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_svr_reconciliation ON shift_variance_resolutions(reconciliation_id);
" 2>&1

or=======
cd c:/systemc/fuelErp && docker exec fuel-erp-postgres psql -U fuel_erp -d fuel_erp -c "
SET search_path TO tenant_acme;

ALTER TABLE shift_pump_assignments DROP CONSTRAINT IF EXISTS shift_pump_assignments_role_type_check;

ALTER TABLE shift_pump_assignments ADD CONSTRAINT shift_pump_assignments_role_type_check CHECK (role_type IN ('pump','shop','lubricant','lpg','spares','other'));

CREATE UNIQUE INDEX IF NOT EXISTS idx_spa_spares ON shift_pump_assignments(shift_id) WHERE role_type = 'spares';

INSERT INTO product_categories (name, description) VALUES ('Shop', 'General shop items: food, beverages, convenience goods'), ('Lubricants', 'Engine oils, gear oils, greases'), ('LPG', 'LPG cylinders and car accessories'), ('Spares', 'Vehicle spare parts') ON CONFLICT (name) DO NOTHING;

UPDATE products SET collection_center = 'lpg' WHERE collection_center = 'accessories';
"

==========build linux binary:
CGO_ENABLED=0 GOOS=linux go build -o fuel-erp-linux ./cmd/api/main.go 2>&1 && echo "Build OK"

===========deploy and restart API container
docker cp fuel-erp-linux fuel-erp-api:/app/fuel-erp && docker restart fuel-erp-api && echo "Deployed"

==========check the api startup logs
sleep 2 && docker logs fuel-erp-api --tail 5 2>&1

==========listing all pumps
docker exec fuel-erp-postgres psql -U fuel_erp -d fuel_erp -c "
SET search_path TO tenant_acme;
SELECT id, name, is_active FROM pumps WHERE station_id = 'a6c84d58-d72d-4051-88cf-70e4a562db82' ORDER BY name;
"

===========get all tables in the database
docker exec fuel-erp-postgres psql -U fuel_erp -d fuel_erp -c "SET search_path TO tenant_acme; SELECT tablename FROM pg_tables WHERE schemaname = 'tenant_acme' ORDER BY tablename;" 2>&1

====dropping columns and tables====
docker exec fuel-erp-postgres psql -U fuel_erp -d fuel_erp -c "
SET search_path TO tenant_acme;

-- Step 1: Drop sales FK columns referencing old fleet tables
ALTER TABLE sales DROP COLUMN IF EXISTS fleet_account_id;
ALTER TABLE sales DROP COLUMN IF EXISTS fleet_vehicle_id;

-- Step 2: Drop old shop tables
DROP TABLE IF EXISTS shop_sale_items CASCADE;
DROP TABLE IF EXISTS shop_sales CASCADE;

===Running a migration to create new table====
docker exec -i fuel-erp-postgres psql -U fuel_erp -d fuel_erp << 'EOF'
SET search_path TO tenant_acme;

-- ─── 009_fleet.sql (new) ──────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS customer_categories (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    name        TEXT        NOT NULL UNIQUE,
    description TEXT,
    is_active   BOOLEAN     NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS customers (
    id             UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    name           TEXT          NOT NULL,
    category_id    UUID          NOT NULL REFERENCES customer_categories(id),
    station_id     UUID          NOT NULL REFERENCES stations(id),
    contact_person TEXT,
    contact_phone  TEXT,
    contact_email  TEXT,
    credit_limit   NUMERIC(12,2) NOT NULL DEFAULT 0,
    billing_cycle  TEXT          NOT NULL DEFAULT 'monthly'
                                 CHECK (billing_cycle IN ('weekly','monthly','bimonthly')),
    is_suspended   BOOLEAN       NOT NULL DEFAULT false,
    status         TEXT          NOT NULL DEFAULT 'Active'
                                 CHECK (status IN ('Active','Limit reached','Suspended','Under Review')),
    created_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_customers_station  ON customers(station_id);
CREATE INDEX IF NOT EXISTS idx_customers_category ON customers(category_id);

CREATE TABLE IF NOT EXISTS customer_vehicles (
    id                 UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id        UUID          NOT NULL REFERENCES customers(id),
    registration       TEXT          NOT NULL,
    make               TEXT,
    model              TEXT,
    fuel_type          TEXT          NOT NULL DEFAULT 'any'
                                     CHECK (fuel_type IN ('PMS','AGO','DPK','any')),
    driver_name        TEXT,
    auth_code          TEXT,
    tx_limit_litres    NUMERIC(10,3),
    daily_limit_litres NUMERIC(10,3),
    is_active          BOOLEAN       NOT NULL DEFAULT true,
    created_at         TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_customer_vehicles_customer ON customer_vehicles(customer_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_customer_vehicles_auth
    ON customer_vehicles(auth_code) WHERE auth_code IS NOT NULL;

CREATE TABLE IF NOT EXISTS customer_transactions (
    id               UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id      UUID          REFERENCES customers(id),
    vehicle_id       UUID          REFERENCES customer_vehicles(id),
    shift_id         UUID          REFERENCES shifts(id),
    cashier_id       UUID          REFERENCES users(id),
    entry_type       TEXT          NOT NULL
                     CHECK (entry_type IN ('opening_balance','sale','charge','payment','reversal','adjustment','writeoff')),
    transaction_type TEXT          NOT NULL DEFAULT 'Debit'
                     CHECK (transaction_type IN ('Debit','Credit')),
    payment_method   TEXT          NOT NULL DEFAULT 'cash'
                     CHECK (payment_method IN ('cash','mpesa','card','credit','invoice')),
    fuel_product        TEXT          CHECK (fuel_product IN ('PMS','AGO','DPK')),
    quantity            NUMERIC(10,3) CHECK (quantity > 0),
    unit_selling_price  NUMERIC(10,4),
    total_selling_price NUMERIC(12,2),
    unit_cost_price     NUMERIC(10,4),
    total_cost_price    NUMERIC(12,2),
    discount_amount     NUMERIC(12,2) NOT NULL DEFAULT 0,
    running_balance  NUMERIC(12,2) NOT NULL DEFAULT 0,
    available_limit  NUMERIC(12,2) NOT NULL DEFAULT 0,
    status           TEXT          NOT NULL DEFAULT 'completed'
                     CHECK (status IN ('completed','void')),
    void_reason      TEXT,
    receipt_number   TEXT,
    lpo_number       TEXT,
    pump_id          UUID          REFERENCES pumps(id),
    centre_id        UUID          REFERENCES centres(id),
    reference_id     UUID,
    reference_type   TEXT,
    notes            TEXT,
    recorded_by      UUID          NOT NULL REFERENCES users(id),
    created_at       TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_customer_tx_customer  ON customer_transactions(customer_id) WHERE customer_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_customer_tx_shift     ON customer_transactions(shift_id) WHERE shift_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_customer_tx_receipt   ON customer_transactions(receipt_number) WHERE receipt_number IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_customer_tx_vehicle   ON customer_transactions(vehicle_id) WHERE vehicle_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_customer_tx_created   ON customer_transactions(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_customer_tx_ref       ON customer_transactions(reference_id) WHERE reference_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS customer_payments (
    id             UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id    UUID          NOT NULL REFERENCES customers(id),
    amount         NUMERIC(12,2) NOT NULL CHECK (amount > 0),
    payment_method TEXT          NOT NULL DEFAULT 'bank_transfer'
                                 CHECK (payment_method IN ('cash','mpesa','bank_transfer','cheque')),
    reference      TEXT,
    notes          TEXT,
    recorded_by    UUID          NOT NULL REFERENCES users(id),
    paid_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    created_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_customer_payments_customer ON customer_payments(customer_id);

ALTER TABLE sales ADD COLUMN IF NOT EXISTS customer_id         UUID REFERENCES customers(id);
ALTER TABLE sales ADD COLUMN IF NOT EXISTS customer_vehicle_id UUID REFERENCES customer_vehicles(id);

CREATE INDEX IF NOT EXISTS idx_sales_customer ON sales(customer_id) WHERE customer_id IS NOT NULL;

SELECT 'customers schema done' AS status;
EOF

===checking if a table exists, eg a table called "centre"====
docker exec fuel-erp-postgres psql -U fuel_erp -d fuel_erp -c "SET search_path TO tenant_acme; SELECT tablename FROM pg_tables WHERE schemaname='tenant_acme' AND tablename LIKE '%cent%';" 2>&1

===checking current columns of a table===
docker exec fuel-erp-postgres psql -U fuel_erp -d fuel_erp -c "SET search_path TO tenant_acme; SELECT column_name, data_type FROM information_schema.columns WHERE table_schema='tenant_acme' AND table_name='sales' ORDER BY ordinal_position;"

=====
# Build Linux binary
cd c:/systemc/fuelErp && CGO_ENABLED=0 GOOS=linux go build -o fuel-erp-linux ./cmd/api/main.go 2>&1
======
# Deploy binary and restart container
docker cp c:/systemc/fuelErp/fuel-erp-linux fuel-erp-api:/app/fuel-erp && docker restart fuel-erp-api

=====
# Login first
TOKEN=$(curl -s -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -H "X-Tenant: acme" \
  -d '{"email":"kelly@acme.com","password":"KellyNewPass99#"}' | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
echo "Token: ${TOKEN:0:40}..."

# List customer categories
curl -s http://localhost:8081/api/v1/customers/categories \
  -H "X-Tenant: acme" \
  -H "Authorization: Bearer $TOKEN" | python3 -m json.tool 2>/dev/null || echo "raw response"

# create a station customer
TOKEN=$(curl -s -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -H "X-Tenant: acme" \
  -d '{"email":"kelly@acme.com","password":"KellyNewPass99#"}' | grep -o '"token":"[^"]*"' | cut -d'"' -f4)

SID="a6c84d58-d72d-4051-88cf-70e4a562db82"
CAT_STATION="5a2366ab-d87c-4aa7-b783-59aed00f9613"

# Create a station account customer
echo "=== Create customer ==="
CUST=$(curl -s -X POST http://localhost:8081/api/v1/customers/ \
  -H "X-Tenant: acme" -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"KCB Bank Kenya Ltd\",\"category_id\":\"$CAT_STATION\",\"station_id\":\"$SID\",\"credit_limit\":200000,\"billing_cycle\":\"monthly\",\"contact_person\":\"James Mwangi\",\"contact_phone\":\"+254722000001\",\"contact_email\":\"fleet@kcbgroup.com\"}")
echo $CUST | python3 -m json.tool
CUST_ID=$(echo $CUST | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['id'])")

# The logs of the api
docker logs fuel-erp-api --tail=10 2>&1

# Check if customer_transactions table exists
docker exec fuel-erp-postgres psql -U fuel_erp -d fuel_erp -c "SET search_path TO tenant_acme; SELECT to_regclass('tenant_acme.customer_transactions');"

# Add vehicle to customer :
TOKEN=$(curl -s -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -H "X-Tenant: acme" \
  -d '{"email":"kelly@acme.com","password":"KellyNewPass99#"}' | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
CUST_ID="3c9ee9a1-c957-4aa0-a60e-9f09369989ce"

# Add a vehicle
echo "=== Add Vehicle ==="
VEH=$(curl -s -X POST "http://localhost:8081/api/v1/customers/$CUST_ID/vehicles" \
  -H "X-Tenant: acme" -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"registration":"KCB 001G","make":"Toyota","model":"Land Cruiser","fuel_type":"AGO","driver_name":"Peter Kamau","tx_limit_litres":150,"daily_limit_litres":300}')
echo $VEH | python3 -m json.tool
VEH_ID=$(echo $VEH | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['id'])")
AUTH_CODE=$(echo $VEH | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['auth_code'])")
echo "Vehicle ID: $VEH_ID, Auth Code: $AUTH_CODE"

TOKEN=$(curl -s -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -H "X-Tenant: acme" \
  -d '{"email":"kelly@acme.com","password":"KellyNewPass99#"}' | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
CUST_ID="3c9ee9a1-c957-4aa0-a60e-9f09369989ce"
VEH_ID="dafc4773-7aac-41e6-af64-65a91a8d90a4"

# Verify vehicle by auth code (simulates POS lookup)
echo "=== Verify Vehicle ==="
curl -s -X POST "http://localhost:8081/api/v1/customers/vehicles/verify" \
  -H "X-Tenant: acme" -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"auth_code":"D0CABD5E"}' | python3 -m json.tool

# Record a credit sale (60L AGO @ KES 165/L = KES 9,900)
echo "=== Credit Sale ==="
curl -s -X POST "http://localhost:8081/api/v1/customers/$CUST_ID/transactions" 2>/dev/null || \
curl -s -X POST "http://localhost:8081/api/v1/customers/$CUST_ID/adjustments" \
  -H "X-Tenant: acme" -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"amount":9900,"direction":"debit","reason":"Fuel sale: 60L AGO @ 165"}' | python3 -m json.tool



# Record debit adjustment (simulates a credit fuel sale of 60L AGO @ 165)
TOKEN=$(curl -s -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -H "X-Tenant: acme" \
  -d '{"email":"kelly@acme.com","password":"KellyNewPass99#"}' | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
CUST_ID="3c9ee9a1-c957-4aa0-a60e-9f09369989ce"
VEH_ID="dafc4773-7aac-41e6-af64-65a91a8d90a4"

echo "=== Debit (charge 9,900) ==="
curl -s -X POST "http://localhost:8081/api/v1/customers/$CUST_ID/adjustments" \
  -H "X-Tenant: acme" -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"amount":9900,"direction":"debit","reason":"Fuel sale: 60L AGO @ KES 165"}' | python3 -m json.tool

# Record a payment of 5,000
echo "=== Payment (5,000) ==="
curl -s -X POST "http://localhost:8081/api/v1/customers/$CUST_ID/payments" \
  -H "X-Tenant: acme" -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"amount":5000,"payment_method":"mpesa","reference":"QHJ345XY","notes":"Partial payment"}' | python3 -m json.tool



# Get statement
TOKEN=$(curl -s -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -H "X-Tenant: acme" \
  -d '{"email":"kelly@acme.com","password":"KellyNewPass99#"}' | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
CUST_ID="3c9ee9a1-c957-4aa0-a60e-9f09369989ce"

echo "=== Account Statement ==="
curl -s "http://localhost:8081/api/v1/customers/$CUST_ID/statement" \
  -H "X-Tenant: acme" -H "Authorization: Bearer $TOKEN" | python3 -m json.tool

# Get current customer (check live balance)
echo "=== Customer Balance ==="
curl -s "http://localhost:8081/api/v1/customers/$CUST_ID/" \
  -H "X-Tenant: acme" -H "Authorization: Bearer $TOKEN" | python3 -c "
import sys,json
d=json.load(sys.stdin)['data']
print(f'Balance: {d[\"current_balance\"]:,.2f}')
print(f'Available: {d[\"available_limit\"]:,.2f}')
print(f'Utilisation: {d[\"credit_utilisation_pct\"]:.1f}%')
"

# Delete old fleet module
rm -rf c:/systemc/fuelErp/internal/modules/fleet && echo "Removed fleet module"

# final build check after a module removal:
cd c:/systemc/fuelErp && CGO_ENABLED=0 GOOS=linux go build -o fuel-erp-linux ./cmd/api/main.go 2>&1 && echo "Build OK"# final build check after a module # 

# final build check after a module removal:
Delete nozzles table as pump is equal to nozzle