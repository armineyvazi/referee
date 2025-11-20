# CORS Issues Troubleshooting Guide

## Common CORS Issues

CORS (Cross-Origin Resource Sharing) is a security feature implemented by browsers that restricts web applications from making requests to domains different from the one that served the web page. This guide helps troubleshoot common CORS issues in the Motorcycle Racing Tournament Management API.

## Symptoms of CORS Issues

1. **403 Forbidden responses** from API endpoints
2. Browser console errors like:
   - "Access to fetch at 'http://localhost:8080/api/...' from origin 'http://127.0.0.1:3000' has been blocked by CORS policy"
   - "No 'Access-Control-Allow-Origin' header is present"
   - "The value of the 'Access-Control-Allow-Origin' header does not match the specified origin"

## Quick Solutions

### 1. Update Backend CORS Configuration

The backend now includes a comprehensive CORS middleware that allows requests from common development origins. If you're still experiencing issues:

1. **Check your frontend origin**:
   - Note the exact URL you're accessing the frontend from (including protocol, domain, and port)
   - Common origins: `http://localhost:3000`, `http://127.0.0.1:3000`, `http://localhost:5173`

2. **Update CORS configuration**:
   - Edit the `.env` file in the backend directory
   - Add your frontend origin to the `ALLOWED_ORIGINS` list
   ```
   ALLOWED_ORIGINS=http://localhost:3000,http://127.0.0.1:3000,your-origin-here
   ```

3. **Restart the backend server**

### 2. Browser Extensions and Proxies

If you need a temporary solution while developing:

1. **Use a CORS browser extension** (development only):
   - [CORS Unblock for Chrome](https://chrome.google.com/webstore/detail/cors-unblock/lfhmikememgdcahcdlaciloancbhjino)
   - [CORS Everywhere for Firefox](https://addons.mozilla.org/en-US/firefox/addon/cors-everywhere/)

2. **Set up a development proxy** in your frontend:
   - For Create React App, add to `package.json`:
     ```json
     "proxy": "http://localhost:8080"
     ```
   - For Vite, use `server.proxy` in `vite.config.js`
   - For Next.js, use API routes or middleware

### 3. Verify Network Requests

To confirm CORS is the issue:

1. Open browser DevTools (F12 or Ctrl+Shift+I / Cmd+Option+I)
2. Go to the Network tab
3. Make the request that's failing
4. Check:
   - If the request shows as "blocked" or with 403 status
   - The Request Headers for the "Origin" header
   - The Response Headers for "Access-Control-Allow-Origin"

## Configuration Reference

### Backend CORS Configuration

The API now uses a flexible CORS middleware that supports:

- Multiple allowed origins
- Environment-based configuration
- Different behavior in development vs. production
- All necessary CORS headers

### .env Configuration

```env
# Comma-separated list of allowed origins
ALLOWED_ORIGINS=http://localhost:3000,http://127.0.0.1:3000,http://localhost:5173
```

### Development Mode

In development mode, the API will:
1. Allow all origins listed in `ALLOWED_ORIGINS`
2. If no origins are specified, allow **any** origin (permissive mode)
3. Enable credentials (cookies, auth headers)
4. Support preflight requests

### Production Mode

In production mode, the API will:
1. Only allow origins explicitly listed in `ALLOWED_ORIGINS` 
2. Filter out `localhost` and `127.0.0.1` origins unless explicitly needed
3. Be more restrictive with headers and methods

## Testing CORS Configuration

You can test if your CORS configuration is working with:

```bash
curl -i -X OPTIONS http://localhost:8080/api/health \
  -H "Origin: http://127.0.0.1:3000" \
  -H "Access-Control-Request-Method: GET"
```

A successful response should include:
```
Access-Control-Allow-Origin: http://127.0.0.1:3000
Access-Control-Allow-Credentials: true
```

## Advanced: Custom CORS Requirements

If you have special CORS requirements:

1. Modify `referee/backend/internal/middleware/cors.go`
2. Add your custom logic for specific routes or origins
3. For route-specific CORS, you can apply the middleware to specific routes

## Security Considerations

For production environments:

1. **Be specific with allowed origins** - never use `*` in production
2. **Limit allowed methods** to only what you need (GET, POST, etc.)
3. **Only expose necessary headers** 
4. **Consider using a reverse proxy** like Nginx or Caddy that can handle CORS

## Further Resources

- [MDN CORS Guide](https://developer.mozilla.org/en-US/docs/Web/HTTP/CORS)
- [Gin CORS Middleware Documentation](https://github.com/gin-contrib/cors)
- [CORS from a Security Perspective](https://portswigger.net/web-security/cors)