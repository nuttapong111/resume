# Resume

เว็บ resume พร้อมหลังบ้านสำหรับเพิ่มและแก้ไขโปรเจกต์

- `frontend/` Vue 3 + TypeScript เสิร์ฟด้วย Caddy ซึ่งส่งต่อ `/api/*` ไปที่ backend
- `backend/` Go + PostgreSQL สร้างตารางและใส่โปรเจกต์ชุดแรกให้เองตอนเริ่มทำงานครั้งแรก

## โครงสร้าง (Clean Architecture)

ชั้นในไม่รู้จักชั้นนอก

| ชั้น | backend/internal | frontend/src |
| --- | --- | --- |
| กฎของข้อมูล | `domain` | `domain` |
| ขั้นตอนการทำงานและ port | `usecase` | `application` |
| สิ่งที่ต่อกับภายนอก | `adapter` (HTTP, PostgreSQL, ความปลอดภัย) | `infrastructure` (เรียก API), `presentation` (หน้าเว็บ) |

ข้อความประวัติ ทักษะ การศึกษา และใบประกาศอยู่ที่ `frontend/src/content/profile.ts`
ส่วนโปรเจกต์แก้ได้จากหลังบ้านที่ `/admin`

## ตัวแปร

| service | ชื่อ | ความหมาย |
| --- | --- | --- |
| backend | `DATABASE_URL` | ที่อยู่ PostgreSQL |
| backend | `SETUP_CODE` | รหัสสำหรับตั้งหรือรีเซ็ตรหัสผ่านที่ `/admin/setup` ยาวอย่างน้อย 24 ตัวอักษร |
| backend | `PORT` | ค่าเริ่มต้น 8080 |
| backend | `INSECURE_COOKIE` | ใส่ `true` เฉพาะตอนรันในเครื่องที่ไม่มี HTTPS |
| frontend | `API_UPSTREAM` | host และ port ของ backend |
| frontend | `VITE_CONTACT_EMAIL` | อีเมลติดต่อบนหน้าเว็บ ใช้ตอน build ถ้าไม่ใส่จะไม่แสดง |

## รันในเครื่อง

ต้องมี Go 1.27, Node.js 22.12 ขึ้นไป และ PostgreSQL

```sh
cd backend
DATABASE_URL=postgres://localhost/resume SETUP_CODE=local-setup-code-for-dev-only INSECURE_COOKIE=true go run ./cmd/api

cd frontend
npm install
npm run dev
```

## เทสต์

```sh
cd backend && TEST_DATABASE_URL=postgres://localhost/resume_test go test ./...
cd frontend && npm test && npm run build
```
