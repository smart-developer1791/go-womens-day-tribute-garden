# 🌸 Women's Day Tribute Garden

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Fiber](https://img.shields.io/badge/Fiber-v2-00ACD7?style=for-the-badge&logo=go&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-Pure_Go-003B57?style=for-the-badge&logo=sqlite&logoColor=white)
![Tailwind](https://img.shields.io/badge/Tailwind-3.0-38B2AC?style=for-the-badge&logo=tailwindcss&logoColor=white)
![Alpine.js](https://img.shields.io/badge/Alpine.js-3.x-8BC0D0?style=for-the-badge&logo=alpinedotjs&logoColor=white)
![Render](https://img.shields.io/badge/Deploy%20on-Render-46E3B7?style=for-the-badge&logo=render)

🌷 A digital flower tribute board where you can plant messages to honor amazing women. Features full-screen SVG animations with roses, butterflies, petals, hearts, and a romantic spring atmosphere.

## ✨ Features

- 🌸 **Plant Tributes** - Create heartfelt tributes for mothers, sisters, friends, teachers, and inspiring women
- 🦋 **Full-Screen SVG Animations** - Roses, butterflies, petals, hearts, sparkles, and flowing ribbons
- 🧩 **Category Filtering** - Filter tributes by relationship type
- ⚡ **Smart Async Validation** - Real-time field checks with debounce and no page reloads
- 🗂️ **CRUD Operations** - Create, read, and delete tributes from the garden
- 📱 **Responsive Design** - Smooth experience on desktop and mobile
- 🌟 **Pre-seeded Data** - Starts with inspiring sample tributes
- ✅ **Pure Go SQLite** - No CGO required

## 🛠️ Tech Stack

| Component | Technology |
|-----------|------------|
| Backend | Go + Fiber v2 |
| Database | GORM + Pure Go SQLite (no CGO) |
| Frontend | Alpine.js 3.x |
| Styling | Tailwind CSS 3.0 |
| Animations | Pure SVG + CSS |

## 🚀 Quick Start

Clone and run:

```bash
git clone https://github.com/smart-developer1791/go-womens-day-tribute-garden
cd go-womens-day-tribute-garden
```

Initialize and run:

```bash
mkdir -p data
go mod tidy
go run .
```

Open http://localhost:3000

## 🔌 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/tributes` | Get all tributes |
| GET | `/api/tributes?category=mother` | Filter by category |
| POST | `/api/tributes` | Create new tribute |
| DELETE | `/api/tributes/:id` | Delete tribute |
| POST | `/api/validate` | Validate single field |

## 🏷️ Categories

- Mother
- Sister
- Daughter
- Wife
- Friend
- Colleague
- Teacher
- Inspiration

## 💐 Flower Types

Rose, Tulip, Lily, Orchid, Sunflower, Peony, Dahlia, Magnolia

## 📁 Project Structure

```text
go-womens-day-tribute-garden/
|-- main.go              # Fiber server + handlers
|-- templates/
|   `-- index.html       # UI with Alpine.js
|-- data/
|   `-- tributes.db      # SQLite database
|-- render.yaml          # Render deployment
`-- README.md
```

## ⚙️ Environment

| Variable | Default | Description |
|----------|---------|-------------|
| PORT | 3000 | Server port |

---

## 🚢 Deploy in 10 seconds

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy)
