# ThaiBev Test Assignment Wrrite Read me

โปรเจกต์นี้แยกเป็น 2 ส่วน
- `test-assignment-thaibev-fe` (Angular Frontend)
- `test-assignment-thaibev-be` (Go + Gin Backend + MongoDB)

## Features
- แสดงโพสต์พร้อมคอมเมนต์
- พิมพ์คอมเมนต์และกด Enter เพื่อส่ง
- ดึง/บันทึกคอมเมนต์ผ่าน API จริง (`GET/POST /comments`)
- เก็บข้อมูลใน MongoDB

## Prerequisites
- Node.js 18+ และ npm
- Go 1.23+
- Docker Desktop (ถ้าจะรัน Mongo ด้วย Docker) ครับ

## Backend Setup (`test-assignment-thaibev-be`)

### 1) ตั้งค่า environment
คัดลอกไฟล์ `.env.example` เป็น `.env` (หรือ set env ใน shell เอง)

`.env.example`
```env
PORT=8080
MONGO_URI=mongodb://localhost:27017
MONGO_DB=thaibev
MONGO_COLLECTION=comments
```

### 2) รัน MongoDB ด้วย Docker
```
cd .\test-assignment-thaibev-be
docker compose up -d
```

### 3) รัน Backend API
```
cd .\test-assignment-thaibev-be
go run .
```

Backend endpoint `http://localhost:8080`

## Frontend Setup (`test-assignment-thaibev-fe`)
```powershell
cd .\test-assignment-thaibev-fe
npm install
npm start / npm serve --open
```

Frontend service `http://localhost:4200`

## API

### `GET /comments`
Get comments

ตัวอย่าง response:
```json
[
  {
    "id": "67c...",
    "author": "Blend 285",
    "message": "have a good day",
    "createdAt": "2026-02-22T15:00:00Z"
  }
]
```

### `POST /comments`
Create new comment

Request body:
```json
{
  "author": "Blend 285",
  "message": "Comment text"
}
```
