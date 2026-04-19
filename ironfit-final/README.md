# IRONFIT — Go + HTML/CSS

Exact visual port of the Figma-generated React/TypeScript codebase to a
pure Go backend with vanilla HTML templates and CSS.

---

## Project structure

```
ironfit-go/
├── main.go                   ← HTTP server + routing
├── handlers/
│   └── handlers.go           ← Page renders + API form handlers
├── templates/
│   ├── base.html             ← Shared navbar, footer, <head>
│   ├── home.html
│   ├── about.html
│   ├── programs.html         ← Includes JS category filter
│   ├── trainers.html
│   ├── pricing.html          ← Includes JS monthly/yearly toggle
│   ├── blog.html
│   ├── contact.html          ← Includes JS form → POST /api/contact
│   ├── login.html            ← Includes JS form → POST /api/login
│   ├── signup.html           ← Includes JS form → POST /api/signup
│   ├── booking.html          ← Includes JS form → POST /api/booking
│   └── dashboard.html
├── static/
│   ├── css/
│   │   ├── theme.css         ← CSS variables (colors, radius — exact copy)
│   │   └── main.css          ← All Tailwind classes translated to vanilla CSS
│   └── js/
│       └── main.js           ← Navbar toggle, toast notifications, logout
└── go.mod
```

---

## Run locally

```bash
go run .
# → http://localhost:8080
```

---

## How React → Go/HTML was converted

| React concept              | Go/HTML equivalent                               |
|----------------------------|--------------------------------------------------|
| `useState` / toggle        | Vanilla JS in a `<script>` block per page        |
| `useNavigate('/path')`     | `<a href="/path">` or `window.location.href`     |
| `motion/react` animations  | CSS `@keyframes` + `animation:` on elements      |
| Supabase API fetch         | `fetch('/api/...')` → Go handler → your DB       |
| `toast.success / error`    | `showToast(msg, type)` in `main.js`              |
| `<Link to=...>`            | `<a href=...>`                                   |
| `{{.ActiveNav}}`           | Go template condition to highlight active nav link |
| shadcn/ui `<Card>`         | `.card.card--dark` CSS class                     |
| shadcn/ui `<Button>`       | `.btn .btn--red / --outline / --ghost` CSS class |
| Lucide React icons         | Lucide CDN (`lucide.createIcons()` on load)      |

---

## Wiring up a real database

In `handlers/handlers.go`, each form handler has a `// TODO` comment.
Replace those with your DB calls. Recommended libraries:

- **PostgreSQL** — `github.com/jackc/pgx/v5`
- **SQLite**     — `github.com/mattn/go-sqlite3`
- **MySQL**      — `github.com/go-sql-driver/mysql`

### Sessions / Auth

Replace the stub `LoginSubmit` with:
1. Query user by email
2. `bcrypt.CompareHashAndPassword(hash, password)`
3. Set a signed cookie: `github.com/gorilla/sessions` or `net/http` cookie

---

## Adding a new page

1. Create `templates/mypage.html` with `{{define "content"}} ... {{end}}`
2. Add a handler in `handlers/handlers.go`:
   ```go
   func MyPage(w http.ResponseWriter, r *http.Request) {
       render(w, "mypage.html", PageData{Title: "My Page — IRONFIT", ActiveNav: "mypage"})
   }
   ```
3. Register the route in `main.go`:
   ```go
   mux.HandleFunc("GET /mypage", handlers.MyPage)
   ```
4. Add the nav link to `base.html` if needed.

---

## Design fidelity notes

- All colours come from `static/css/theme.css` — same CSS variables as
  the original `src/styles/theme.css`.
- Layout, spacing, grid, typography: `static/css/main.css` translates
  each Tailwind class used in the React files class-for-class.
- Framer Motion `whileInView` → CSS `@keyframes fadeInUp` + an
  `IntersectionObserver` in `main.js` that unpauses the animation when
  the element enters the viewport.
