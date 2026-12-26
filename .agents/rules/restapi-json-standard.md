# Rule: REST API JSON Standard

All `/api/v1/*` endpoints **MUST** return a consistent JSON envelope:

- **Success (`200`, `201`)**:
  ```json
  {
    "success": true,
    "message": "OK",
    "data": {}
  }
  ```
- **Paginated List (`200`)**:
  ```json
  {
    "success": true,
    "message": "OK",
    "data": [],
    "meta": {
      "page": 1,
      "limit": 20,
      "total": 42
    }
  }
  ```
- **Error (`400`, `401`, `403`, `404`, `422`, `500`)**:
  ```json
  {
    "success": false,
    "message": "Human-readable error summary",
    "error": "optional_machine_code"
  }
  ```
