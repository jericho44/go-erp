# Product Overview

## Go-ERP: Enterprise Resource Planning System

A production-ready, modular monolith ERP application built with Go 1.24+ designed for enterprise resource management including inventory, finance, sales, purchasing, assets, HR/employee management, and reporting.

### Core Purpose

Provides a comprehensive ERP foundation with built-in authentication, role-based access control (RBAC), and modular architecture that supports business operations across multiple domains while maintaining data integrity and audit trails.

### Key Features

- Multi-tenant company management
- Employee and user management with RBAC
- Inventory management with stock tracking
- Financial accounting and transaction management
- Purchase order and vendor management
- Sales order and customer management
- Fixed asset tracking and depreciation
- Master data management (customers, vendors, products, categories)
- Comprehensive reporting across all modules
- Audit trail for all business transactions

### Architecture Philosophy

Modular monolith architecture where each business domain is isolated within its own module, enabling future microservice extraction if needed. All modules follow strict layering (controller → service → repository → entity) with no inter-module coupling.
