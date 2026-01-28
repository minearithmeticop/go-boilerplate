# Go Microservice Boilerplate

โปรเจคนี้เป็นต้นแบบ (boilerplate) สำหรับการพัฒนาไมโครเซอร์วิสด้วยภาษา Go ที่มีโครงสร้างแบบ clean architecture และปฏิบัติตามแนวทางที่ดีที่สุดในอุตสาหกรรม

## คุณสมบัติ

- **Clean Architecture**: โค้ดมีการจัดระเบียบด้วยการแบ่งแยกความรับผิดชอบที่ชัดเจน
- **Dependency Injection**: คอมโพเนนต์ที่ไม่พึ่งพากันมากเกินไปทำให้ทดสอบได้ง่ายขึ้น
- **Structured Error Handling**: การจัดการข้อผิดพลาดที่สอดคล้องกันทั่วทั้งแอปพลิเคชัน
- **Database Integration**: รองรับ SQL Server พร้อมการจัดการ connection pooling
- **Request Validation**: ตรวจสอบข้อมูลนำเข้าพร้อมข้อความแสดงข้อผิดพลาดที่ละเอียด
- **Middleware Support**: มี middleware สำหรับการบันทึกล็อก, การกู้คืนจากข้อผิดพลาด และสามารถขยายได้
- **Structured Logging**: การบันทึกล็อกแบบ JSON และแบบคอนโซลพร้อมระดับที่กำหนดค่าได้
- **Environment Configuration**: รองรับหลายสภาพแวดล้อมการทำงาน
- **Graceful Shutdown**: ปิดทรัพยากรอย่างถูกต้องเมื่อหยุดบริการ
- **Docker Support**: พร้อมใช้งานกับ Docker

## โครงสร้างโปรเจค

```
microservice/
├── cmd/              # จุดเริ่มต้นของแอปพลิเคชัน
│   ├── api/          # เซิร์ฟเวอร์ API หลัก
│   └── migrate/      # เครื่องมือสำหรับการ migrate ฐานข้อมูล
├── internal/         # โค้ดภายในที่ไม่เปิดเผยสู่ภายนอก
│   ├── app/          # การตั้งค่าและองค์ประกอบของแอปพลิเคชัน
│   ├── core/         # คอมโพเนนต์หลัก (config, db, errors, middleware, server)
│   └── modules/      # ฟีเจอร์ทางธุรกิจแบ่งตามโดเมน
│       └── health/   # โมดูลตรวจสอบสถานะ
├── pkg/              # ไลบรารีที่สามารถนำไปใช้ซ้ำและเปิดเผยสู่ภายนอก
│   ├── logger/       # แพ็คเกจการบันทึกล็อก
│   └── response/     # การตอบกลับ API ที่เป็นมาตรฐาน
├── migrations/       # ไฟล์ SQL สำหรับการ migrate
├── build/            # ไฟล์ที่สร้างขึ้นจากการ build
├── .env.example      # ตัวอย่างไฟล์ตัวแปรสภาพแวดล้อม
├── docker-compose.yaml # การตั้งค่า Docker-compose
├── go.mod            # โมดูล Go
└── Makefile          # คำสั่งสำหรับการ build และการพัฒนา
```

## รูปแบบสถาปัตยกรรม

โปรเจคนี้ใช้ Clean Architecture ในรูปแบบที่ปรับแต่งโดยแบ่งเป็นชั้นต่างๆ ดังนี้:

1. **Controller Layer**: จัดการคำขอและการตอบกลับ HTTP
2. **Service Layer**: ประกอบด้วยตรรกะทางธุรกิจ
3. **Repository Layer**: จัดการการเข้าถึงข้อมูล
4. **Entity Layer**: โมเดลโดเมนหลัก
5. **DTO Layer**: Data Transfer Objects สำหรับสัญญา API

## การเริ่มต้นใช้งาน

### ความต้องการเบื้องต้น

- Go 1.23.x หรือสูงกว่า
- Git
- Make (สำหรับสคริปต์การพัฒนา)
- SQL Server (หรือ Docker สำหรับการพัฒนาแบบ containerized)

### ติดตั้ง Make

Windows:
```bash
winget install ezwinports.make
```
หลังจากติดตั้ง Make แล้ว ให้ปิดและเปิด VSCode ใหม่ (หรือ terminal ใหม่) เพื่อให้ระบบอัปเดต PATH

### กรณีใช้งานคำสั่ง Make ไม่ได้

หากเกิด error ว่าไม่พบคำสั่ง เช่น `golangci-lint` หรือ `swag` ให้ตรวจสอบว่า `GOPATH/bin` อยู่ใน PATH แล้วหรือไม่

การเพิ่ม GOPATH/bin เข้าไปใน PATH:

Windows (Command Prompt):
```cmd
set PATH=%PATH%;%USERPROFILE%\go\bin
```

Windows (PowerShell):
```powershell
$env:Path += ";$env:USERPROFILE\go\bin"
```

หากต้องการตั้งค่าถาวร ให้เพิ่ม `%USERPROFILE%\go\bin` เข้าไปใน Environment Variables ของ Windows


### การตั้งค่าสภาพแวดล้อมการพัฒนา

1. โคลนที่เก็บโค้ด:

   ```bash
   git clone <repository-url>
   cd microservice
   ```

2. ติดตั้งเครื่องมือสำหรับการพัฒนาที่จำเป็น:

   ```bash
   make setup-dev
   ```

3. คัดลอกไฟล์ตัวแปรสภาพแวดล้อมและแก้ไขตามความต้องการ:

   ```bash
   cp .env.example .env
   ```

4. เริ่มฐานข้อมูลโดยใช้ Docker:

   ```bash
   docker-compose up -d
   ```

5. ทำการ migrate ฐานข้อมูล:

   ```bash
   make migrate
   ```

6. รันแอปพลิเคชัน:

   ```bash
   make run
   ```

## คำสั่งสำหรับการพัฒนาที่ใช้บ่อย

### รันแอปพลิเคชัน

```bash
make run
```

### สร้างไบนารี

```bash
make build
```

### รันการทดสอบ

```bash
make test
```

### รันเครื่องมือตรวจสอบโค้ด (Linters)

```bash
make lint
```

### ทำการ Migrate ฐานข้อมูล

```bash
make migrate
```

## โครงสร้าง API

### Health Check

- GET `/api/v1/health`: ตรวจสอบสถานะของบริการ

## การตั้งค่า

การตั้งค่าจัดการผ่านตัวแปรสภาพแวดล้อม (หรือไฟล์ .env):

| ตัวแปร               | คำอธิบาย                              | ค่าเริ่มต้น |
| -------------------- | ------------------------------------- | ----------- |
| SERVER_ADDRESS       | ที่อยู่เซิร์ฟเวอร์ HTTP               | :8080       |
| ENV                  | สภาพแวดล้อม (development, production) | development |
| DB_SERVER            | ชื่อโฮสต์เซิร์ฟเวอร์ฐานข้อมูล         | -           |
| DB_PORT              | พอร์ตเซิร์ฟเวอร์ฐานข้อมูล             | -           |
| DB_NAME              | ชื่อฐานข้อมูล                         | -           |
| DB_USER              | ชื่อผู้ใช้ฐานข้อมูล                   | -           |
| DB_PASSWORD          | รหัสผ่านฐานข้อมูล                     | -           |
| DB_MAX_OPEN_CONNS    | จำนวนการเชื่อมต่อฐานข้อมูลสูงสุด      | 25          |
| DB_MAX_IDLE_CONNS    | จำนวนการเชื่อมต่อที่ไม่ใช้งานสูงสุด   | 5           |
| DB_CONN_MAX_LIFETIME | อายุการเชื่อมต่อ (วินาที)             | 300         |
| LOG_LEVEL            | ระดับล็อก (debug, info, warn, error)  | info        |
| LOG_FORMAT           | รูปแบบล็อก (json, console)            | json        |

## แนวทางปฏิบัติที่ดีที่ใช้

- **Module Encapsulation**: แต่ละโมดูลโดเมนมี controllers, services, repositories ของตัวเอง
- **Dependency Inversion**: โมดูลระดับสูงไม่พึ่งพาการติดตั้งโมดูลระดับต่ำ
- **Interface Segregation**: ไคลเอนต์พึ่งพาเฉพาะอินเทอร์เฟซที่ใช้เท่านั้น
- **Structured Logging**: การบันทึกล็อกตามบริบทพร้อมข้อมูลที่มีโครงสร้าง
- **Error Wrapping**: ข้อผิดพลาดเก็บรักษาบริบทเมื่อเคลื่อนที่ขึ้นไปตาม call stack
- **Request Validation**: การตรวจสอบข้อมูลนำเข้าทำในช่วงต้นของวงจรคำขอ
- **Response Standardization**: รูปแบบการตอบกลับ API ที่สอดคล้องกัน
- **Graceful Shutdown**: การทำความสะอาดทรัพยากรอย่างเหมาะสมเมื่อปิดระบบ
- **Environment Configuration**: การตั้งค่าผ่านตัวแปรสภาพแวดล้อม
- **Code Quality Tools**: การตรวจสอบโค้ด, การจัดรูปแบบ และการทดสอบถูกรวมเข้าไปในขั้นตอนการพัฒนา

## การมีส่วนร่วม

1. ตรวจสอบให้แน่ใจว่าคุณได้รัน `make setup-dev` เพื่อติดตั้งเครื่องมือที่จำเป็นทั้งหมด
2. สร้างแบรนช์ใหม่สำหรับฟีเจอร์ของคุณ
3. ทำการเปลี่ยนแปลงและตรวจสอบให้แน่ใจว่าการทดสอบและการตรวจสอบโค้ดทั้งหมดผ่าน
4. ส่ง pull request
