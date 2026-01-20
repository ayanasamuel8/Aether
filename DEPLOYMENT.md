# Aether - Production Deployment Guide

Complete guide for deploying the Aether stack to production.

## 🌐 Deployment Options

### Recommended Stack
- **Backend:** Railway or Fly.io
- **Frontend:** Vercel or Netlify
- **Database:** Supabase (hosted)

## 1. Backend Deployment

### Option A: Railway (Recommended)

**Why Railway:**
- Automatic Go detection
- Built-in environment variables
- Free tier available
- Simple deployment

**Steps:**

1. **Install Railway CLI**
```bash
npm install -g @railway/cli
railway login
```

2. **Initialize Project**
```bash
cd backend
railway init
```

3. **Set Environment Variables**
```bash
railway variables set PORT=8080
railway variables set SUPABASE_URL=your-supabase-url
railway variables set SUPABASE_SERVICE_ROLE_KEY=your-key
railway variables set OPENAI_API_KEY=your-key
```

4. **Deploy**
```bash
railway up
```

5. **Get Public URL**
```bash
railway domain
# Note this URL for frontend configuration
```

### Option B: Fly.io

1. **Install Fly CLI**
```bash
curl -L https://fly.io/install.sh | sh
fly auth login
```

2. **Create fly.toml**
```toml
app = "aether-backend"

[build]
  [build.args]
    GO_VERSION = "1.21"

[env]
  PORT = "8080"

[[services]]
  internal_port = 8080
  protocol = "tcp"

  [[services.ports]]
    handlers = ["http"]
    port = 80

  [[services.ports]]
    handlers = ["tls", "http"]
    port = 443
```

3. **Set Secrets**
```bash
fly secrets set SUPABASE_URL=your-url
fly secrets set SUPABASE_SERVICE_ROLE_KEY=your-key
fly secrets set OPENAI_API_KEY=your-key
```

4. **Deploy**
```bash
fly deploy
```

### Option C: Google Cloud Run

1. **Create Dockerfile**
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /aether-api cmd/api/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /aether-api .
EXPOSE 8080
CMD ["./aether-api"]
```

2. **Build and Push**
```bash
gcloud builds submit --tag gcr.io/PROJECT-ID/aether-backend
```

3. **Deploy**
```bash
gcloud run deploy aether-backend \
  --image gcr.io/PROJECT-ID/aether-backend \
  --platform managed \
  --region us-central1 \
  --allow-unauthenticated \
  --set-env-vars "SUPABASE_URL=your-url,PORT=8080" \
  --set-secrets "SUPABASE_SERVICE_ROLE_KEY=supabase-key:latest"
```

## 2. Frontend Deployment

### Option A: Vercel (Recommended)

**Why Vercel:**
- Optimized for Vite/React
- Automatic HTTPS
- Edge network
- Preview deployments

**Steps:**

1. **Install Vercel CLI**
```bash
npm install -g vercel
```

2. **Configure Environment**

Create `vercel.json`:
```json
{
  "framework": "vite",
  "buildCommand": "npm run build",
  "outputDirectory": "dist",
  "installCommand": "npm install",
  "devCommand": "npm run dev"
}
```

3. **Set Environment Variables**

In Vercel Dashboard or CLI:
```bash
vercel env add VITE_API_URL production
# Enter: https://your-backend-url.railway.app

vercel env add VITE_SUPABASE_URL production
# Enter: https://your-project.supabase.co

vercel env add VITE_SUPABASE_ANON_KEY production
# Enter: your-anon-key
```

4. **Deploy**
```bash
cd frontend
vercel --prod
```

### Option B: Netlify

1. **Install Netlify CLI**
```bash
npm install -g netlify-cli
netlify login
```

2. **Create netlify.toml**
```toml
[build]
  command = "npm run build"
  publish = "dist"

[[redirects]]
  from = "/*"
  to = "/index.html"
  status = 200
```

3. **Set Environment Variables**
```bash
netlify env:set VITE_API_URL https://your-backend-url.railway.app
netlify env:set VITE_SUPABASE_URL https://your-project.supabase.co
netlify env:set VITE_SUPABASE_ANON_KEY your-anon-key
```

4. **Deploy**
```bash
cd frontend
netlify deploy --prod
```

### Option C: Cloudflare Pages

1. **Install Wrangler**
```bash
npm install -g wrangler
wrangler login
```

2. **Create wrangler.toml**
```toml
name = "aether-frontend"
type = "webpack"
account_id = "your-account-id"
workers_dev = true
compatibility_date = "2024-01-21"

[site]
bucket = "./dist"

[env.production]
name = "aether-frontend"
```

3. **Deploy**
```bash
cd frontend
npm run build
wrangler pages publish dist
```

## 3. Database Configuration

### Supabase Production Setup

1. **Review RLS Policies**
```sql
-- Ensure RLS is enabled
ALTER TABLE projects ENABLE ROW LEVEL SECURITY;
ALTER TABLE nodes ENABLE ROW LEVEL SECURITY;
ALTER TABLE edges ENABLE ROW LEVEL SECURITY;

-- Verify policies are correct
SELECT * FROM pg_policies WHERE tablename IN ('projects', 'nodes', 'edges');
```

2. **Enable Authentication**
- Go to **Authentication** → **Providers**
- Enable **Email** (already configured)
- Optional: Enable OAuth providers (Google, GitHub)

3. **Configure CORS**
- Go to **Project Settings** → **API**
- Add your frontend domain to **CORS Origins**
- Example: `https://aether.vercel.app`

4. **Set Up Backups**
- Go to **Database** → **Backups**
- Enable automatic daily backups
- Configure retention policy

## 4. Environment Variables Summary

### Backend (.env or hosting platform)
```bash
PORT=8080
SUPABASE_URL=https://your-project.supabase.co
SUPABASE_SERVICE_ROLE_KEY=your-service-role-key
OPENAI_API_KEY=sk-your-openai-key
MCP_ENDPOINT=http://localhost:3000  # Optional
```

### Frontend (.env or hosting platform)
```bash
VITE_API_URL=https://your-backend.railway.app
VITE_SUPABASE_URL=https://your-project.supabase.co
VITE_SUPABASE_ANON_KEY=your-anon-key
```

## 5. Post-Deployment Checklist

### Backend
- [ ] Health check endpoint responds: `curl https://your-backend.railway.app/health`
- [ ] CORS headers allow frontend domain
- [ ] Supabase connection works
- [ ] Environment variables are set
- [ ] Logs are accessible

### Frontend
- [ ] Application loads without errors
- [ ] Can create and view projects
- [ ] Authentication works
- [ ] Auto-save functions correctly
- [ ] Toast notifications appear
- [ ] No console errors

### Database
- [ ] RLS policies are enabled
- [ ] Migration was applied
- [ ] Backups are configured
- [ ] API keys are secure

## 6. Monitoring & Logging

### Backend Monitoring

**Railway:**
- View logs: `railway logs`
- Metrics available in dashboard

**Fly.io:**
- View logs: `fly logs`
- Metrics: `fly dashboard`

**Cloud Run:**
- Logs in Cloud Logging
- Metrics in Cloud Monitoring

### Frontend Monitoring

**Vercel:**
- Analytics in Vercel Dashboard
- Real User Monitoring (RUM)

**Netlify:**
- Analytics in Netlify Dashboard
- Function logs

### Supabase Monitoring
- Database metrics in Supabase Dashboard
- API usage and quotas
- Real-time connections

## 7. Security Hardening

### Backend Security
1. **Environment Variables:** Never commit `.env` files
2. **CORS:** Restrict to specific domains in production
3. **Rate Limiting:** Add middleware for API rate limiting
4. **Authentication:** Validate JWT tokens properly
5. **HTTPS:** Ensure all traffic is over HTTPS

### Frontend Security
1. **API Keys:** Only use `anon` key (not `service_role`)
2. **RLS:** Rely on Supabase RLS, not client-side checks
3. **XSS Protection:** React handles by default, verify no `dangerouslySetInnerHTML`
4. **Dependencies:** Regularly update and audit (`npm audit`)

### Database Security
1. **RLS Policies:** Verify they work as expected
2. **Service Role Key:** Keep secure, never expose to frontend
3. **SSL:** Enforce SSL connections
4. **Audit Logs:** Monitor unusual activity

## 8. Performance Optimization

### Backend
- **Caching:** Add Redis for frequently accessed data
- **Database Indexing:** Already configured in migration
- **Connection Pooling:** Use Supabase connection pooler
- **CDN:** Use CloudFlare for static assets

### Frontend
- **Code Splitting:** Vite handles automatically
- **Image Optimization:** Use WebP format
- **Lazy Loading:** Load React Flow components on demand
- **Service Worker:** Add for offline support

## 9. CI/CD Pipeline (Optional)

### GitHub Actions Example

**.github/workflows/deploy.yml**
```yaml
name: Deploy Aether

on:
  push:
    branches: [main]

jobs:
  deploy-backend:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - name: Deploy to Railway
        run: |
          npm install -g @railway/cli
          railway up --service backend
        env:
          RAILWAY_TOKEN: ${{ secrets.RAILWAY_TOKEN }}

  deploy-frontend:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - name: Deploy to Vercel
        run: |
          npm install -g vercel
          cd frontend
          vercel --prod --token ${{ secrets.VERCEL_TOKEN }}
```

## 10. Rollback Strategy

### Backend Rollback
**Railway:** `railway rollback` or redeploy previous version  
**Fly.io:** `fly releases` then `fly deploy --image-ref <previous-version>`  
**Cloud Run:** Deploy previous image tag

### Frontend Rollback
**Vercel:** Rollback in dashboard to previous deployment  
**Netlify:** Rollback in dashboard or `netlify rollback`

### Database Rollback
- Use Supabase backups to restore
- Manual SQL migration rollback if needed

## 🚀 You're Live!

Your Aether stack is now deployed to production. Monitor logs and metrics to ensure everything runs smoothly.

### Support Resources
- **Backend Logs:** Check hosting platform dashboard
- **Frontend Logs:** Check browser console and hosting analytics
- **Database:** Supabase dashboard monitoring
- **Issues:** GitHub Issues or support channels
