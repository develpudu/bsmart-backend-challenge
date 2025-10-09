# Deployment Guide - Vercel + Supabase

This guide explains how to deploy the BSmart Backend Challenge to Vercel using Supabase as the PostgreSQL database provider.

## Prerequisites

- [Vercel Account](https://vercel.com)
- [Supabase Account](https://supabase.com)
- Git repository with the project code

## Step 1: Setup Supabase Database

1. **Create a new Supabase project:**
   - Go to [Supabase Dashboard](https://app.supabase.com)
   - Click "New Project"
   - Choose your organization
   - Enter project name: `bsmart-backend-challenge`
   - Enter database password (save this!)
   - Select region closest to your users
   - Click "Create new project"

2. **Get your database URL:**
   - Go to Project Settings → Database
   - Copy the "Connection string" under "Connection pooling"
   - It should look like: `postgresql://postgres:[YOUR-PASSWORD]@db.[PROJECT-REF].supabase.co:5432/postgres`

3. **Configure database access:**
   - Go to Project Settings → Database
   - Scroll down to "Connection pooling"
   - Enable "Use connection pooling"
   - Set Pool Mode to "Transaction"
   - Note the pooled connection string (this is what we'll use)

## Step 2: Deploy to Vercel

1. **Connect your repository to Vercel:**
   - Go to [Vercel Dashboard](https://vercel.com/dashboard)
   - Click "New Project"
   - Import your Git repository
   - Select the repository containing this project

2. **Configure build settings:**
   - Framework Preset: Other
   - Root Directory: `./` (leave as default)
   - Build Command: `go build -o main cmd/server/main.go`
   - Output Directory: `./` (leave as default)
   - Install Command: (leave empty)

3. **Set environment variables:**
   In the Vercel project settings, add these environment variables:

   ```env
   # Database Configuration (Supabase)
   DATABASE_URL=postgresql://postgres:[YOUR-PASSWORD]@db.[PROJECT-REF].supabase.co:5432/postgres?sslmode=require

   # Server Configuration
   SERVER_HOST=0.0.0.0
   SERVER_PORT=8080

   # JWT Configuration
   JWT_SECRET=your-super-secure-jwt-secret-key-for-production
   JWT_EXPIRATION=24h

   # Logger Configuration
   LOGGER_LEVEL=info
   LOGGER_FORMAT=json

   # WebSocket Configuration
   WS_READ_BUFFER_SIZE=1024
   WS_WRITE_BUFFER_SIZE=1024
   ```

4. **Deploy:**
   - Click "Deploy"
   - Wait for the build to complete
   - Your API will be available at `https://bsmart-backend-challenge.vercel.app`

## Step 3: Initialize Database Schema

After deployment, you need to run migrations to create the database schema:

1. **Option A: Use Supabase SQL Editor**
   - Go to your Supabase project dashboard
   - Navigate to SQL Editor
   - Create and run the migration SQL manually

2. **Option B: Use a temporary deployment script**
   - Create a temporary endpoint that runs migrations
   - Call it once after deployment
   - Remove the endpoint for security

## Step 4: Seed Database (Optional)

To populate the database with test data:

1. **Create a seeder endpoint** (temporary):
   ```go
   // Add to your routes (temporarily)
   router.POST("/admin/seed", func(c *gin.Context) {
       // Run seeder logic here
       // Remove this endpoint after use
   })
   ```

2. **Call the seeder endpoint once**
3. **Remove the endpoint** for security

## Step 5: Test Deployment

1. **Health Check:**
   ```bash
   curl https://bsmart-backend-challenge.vercel.app/health
   ```

2. **API Endpoints:**
   ```bash
   # Register a user
   curl -X POST https://bsmart-backend-challenge.vercel.app/api/v1/auth/register \
     -H "Content-Type: application/json" \
     -d '{"username":"testuser","email":"test@example.com","password":"password123","role":"client"}'

   # Login
   curl -X POST https://bsmart-backend-challenge.vercel.app/api/v1/auth/login \
     -H "Content-Type: application/json" \
     -d '{"username":"testuser","password":"password123"}'

   # Get products
   curl https://bsmart-backend-challenge.vercel.app/api/v1/products
   ```

3. **WebSocket Connection:**
   ```javascript
   const ws = new WebSocket('wss://bsmart-backend-challenge.vercel.app/ws');
   ws.onopen = () => console.log('Connected to WebSocket');
   ws.onmessage = (event) => console.log('Received:', JSON.parse(event.data));
   ```

## Environment Variables Reference

| Variable | Description | Example |
|----------|-------------|---------|
| `DATABASE_URL` | Supabase PostgreSQL connection string | `postgresql://postgres:password@db.xxx.supabase.co:5432/postgres` |
| `JWT_SECRET` | Secret key for JWT token signing | `your-super-secure-secret-key` |
| `JWT_EXPIRATION` | JWT token expiration time | `24h` |
| `LOGGER_LEVEL` | Logging level | `info` |
| `LOGGER_FORMAT` | Log output format | `json` |
| `SERVER_HOST` | Server bind address | `0.0.0.0` |
| `SERVER_PORT` | Server port | `8080` |

## Troubleshooting

### Common Issues

**Build Fails:**
- Ensure Go version is compatible (1.25.1)
- Check that all dependencies are in go.mod
- Verify vercel.json configuration

**Database Connection Fails:**
- Verify DATABASE_URL is correct
- Check Supabase project is running
- Ensure SSL mode is set to 'require' for Supabase
- Verify connection pooling is enabled

**WebSocket Issues:**
- Vercel supports WebSockets but with limitations
- Consider using Server-Sent Events (SSE) as alternative
- WebSocket connections may timeout after 10 seconds on Vercel

**Environment Variables Not Loading:**
- Verify all required environment variables are set in Vercel dashboard
- Check variable names match exactly (case-sensitive)
- Redeploy after adding new environment variables

### Performance Considerations

1. **Cold Starts:** Vercel functions have cold start delays
2. **Connection Pooling:** Use Supabase connection pooling for better performance
3. **Timeouts:** Vercel functions timeout after 10 seconds (Hobby) or 60 seconds (Pro)
4. **Memory Limits:** Default 1024MB, can be increased on Pro plans

### Security Best Practices

1. **Environment Variables:** Never commit secrets to Git
2. **JWT Secret:** Use a strong, random secret key
3. **Database Access:** Use connection pooling and prepared statements
4. **CORS:** Configure appropriate CORS settings for production
5. **Rate Limiting:** Consider implementing rate limiting for production

## Production Checklist

- [ ] Database URL configured correctly
- [ ] Strong JWT secret set
- [ ] All environment variables configured
- [ ] Database schema migrated
- [ ] Test data seeded (if needed)
- [ ] Health check endpoint working
- [ ] API endpoints responding correctly
- [ ] WebSocket connections working
- [ ] CORS configured for your frontend domain
- [ ] Error logging configured
- [ ] Performance monitoring set up

## Monitoring and Maintenance

1. **Vercel Analytics:** Enable to monitor performance
2. **Supabase Monitoring:** Use Supabase dashboard for database metrics
3. **Error Tracking:** Consider integrating Sentry or similar
4. **Uptime Monitoring:** Set up external uptime monitoring
5. **Database Backups:** Supabase provides automatic backups

## Cost Considerations

**Vercel:**
- Hobby Plan: Free with limitations
- Pro Plan: $20/month per user

**Supabase:**
- Free Tier: 500MB database, 2GB bandwidth
- Pro Plan: $25/month per project

For production use, consider the Pro plans for both services to ensure reliability and performance.