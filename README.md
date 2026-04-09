# Appointment Management System (Microservices)

## 1. Project Overview and Purpose
This project is a microservices-based system. The system manages medical appointments and doctor records. It is structured into two independent services: **DoctorService** and **AppointmentService**.

---

## 2. Service Responsibilities

### **Doctor Service**
* **Data Ownership:** Manages doctor profiles (Names, Specializations,Emails).
* **Responsibility:** It provides an interface to create, update, and retrieve doctor information.

### **Appointment Service**
* **Data Ownership:** Manages appointment schedules (Doctors Id, Statuses,General information).
* **Responsibility:** Handles the booking logic. It depends on the Doctor Service to validate that a doctor exists before an appointment can be successfully created or updated.

---

## 3. Folder Structure and Dependency Flow
Both services follow **Clean Architecture** principles to ensure maintainability and testability:

```text
internal/
├── domain/     # Core entities
├── usecase/    # Business logic orchestration (Depends on Domain)
├── repository/ # Data persistence logic (Depends on Domain & DAO)
│   └── dao/    # Data Access Objects (BSON/Database mapping)
├── transport/  # External communication layer (HTTP/Gin Handlers)
└── client/     # (AppointmentService only) Logic for calling DoctorService
```

---

## 4. Inter-service communication
Appointment Service calls the Doctor Service when creating new appointment to check doctor existing.

The DoctorClient in Appointment Service sends a GET request to the Doctor Service.


---
## 5. Why a Shared Database Was Not Used

Each service can change its schema without requiring code change in the other service.

We can use different database technologies for each service if needed (e.g., MongoDB for flexible doctor profiles and a Relational DB for appointments).


---
## 6. How to run the project 

```
cd DoctorService
go mod tidy
go run cmd/doctor-service/main.go
```

```
cd AppointmentService
go mod tidy
go run cmd/appointment-service/main.go
```