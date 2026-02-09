# Shopping Cart - Simple Backend + Frontend

Backend (Go):

- Run from backend folder:

```
cd "c:/Users/Bomma/OneDrive/Desktop/Shopping Cart/backend"
go mod tidy
go run .
```

This starts the API on `:8080` using sqlite `shopping.db`.

Docker (run backend without installing Go):

 - From project root you can build and run using Docker Compose:

```bash
cd "c:/Users/Bomma/OneDrive/Desktop/Shopping Cart"
docker compose up --build
```

This will build the backend image and run the API on `:8080`. The sqlite file is persisted to `backend/shopping.db` on the host.

The frontend will be built and served via nginx and exposed on `:3000`.

After running `docker compose up --build`, open:

- http://localhost:3000  (frontend)
- http://localhost:8080  (backend API)

Frontend (React):

- From frontend folder:

```
cd "c:/Users/Bomma/OneDrive/Desktop/Shopping Cart/frontend"
npm install
npm start
```

Notes:
- API endpoints are as required in the task. Include `Authorization: Bearer <token>` header for cart/order endpoints.
