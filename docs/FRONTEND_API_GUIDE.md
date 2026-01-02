# ChartWise API - Frontend Integration Guide

**Version:** 1.0.0  
**Last Updated:** January 2, 2026  
**API Base URL:** `http://localhost:8080` (Development) | `https://api.chartwise.com` (Production)  
**API Version:** v1

---

## Table of Contents

1. [Quick Start](#quick-start)
2. [API Overview](#api-overview)
3. [Authentication & Headers](#authentication--headers)
4. [Response Format](#response-format)
5. [Error Handling](#error-handling)
6. [Core Endpoints](#core-endpoints)
7. [Data Types & Models](#data-types--models)
8. [Code Examples](#code-examples)
9. [Performance & Best Practices](#performance--best-practices)
10. [Rate Limiting & Throttling](#rate-limiting--throttling)
11. [CORS Configuration](#cors-configuration)
12. [Troubleshooting](#troubleshooting)

---

## Quick Start

### Installation

For Tanstack React + TypeScript:

```bash
npm install axios tanstack/react-query
# or
yarn add axios @tanstack/react-query
```

### Basic Setup

```typescript
import axios, { AxiosInstance } from 'axios';
import { useQuery, useMutation } from '@tanstack/react-query';

const apiClient: AxiosInstance = axios.create({
  baseURL: process.env.REACT_APP_API_URL || 'http://localhost:8080',
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add request interceptor for logging/debugging
apiClient.interceptors.request.use((config) => {
  console.log(`${config.method?.toUpperCase()} ${config.url}`);
  return config;
});

// Add response interceptor for error handling
apiClient.interceptors.response.use(
  (response) => response,
  (error) => {
    console.error('API Error:', error.response?.data || error.message);
    return Promise.reject(error);
  }
);

export default apiClient;
```

### Verify API Connection

```typescript
// Simple health check
async function checkAPIHealth() {
  try {
    const response = await apiClient.get('/healthz');
    console.log('API Status:', response.data);
  } catch (error) {
    console.error('API is down');
  }
}
```

---

## API Overview

ChartWise API provides endpoints for:

- **Health Monitoring:** API status and readiness checks
- **Exchange Information:** Available cryptocurrency exchanges and their symbols
- **Market Data:** Trading symbols for specific exchanges (Spot & Swap markets)
- **OHLCV Data:** Historical candlestick data for charting and analysis

### Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Frontend Application                      │
│              (Tanstack React + TypeScript)                  │
└──────────────────────┬──────────────────────────────────────┘
                       │ HTTP/REST
┌──────────────────────▼──────────────────────────────────────┐
│                   ChartWise API (Go/Gin)                     │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌───────────┐   │
│  │ Handlers │→ │ Services │→ │ CCXT Lib │→ │ Exchanges │   │
│  └──────────┘  └──────────┘  └──────────┘  └───────────┘   │
│  (HTTP Layer)  (Business)    (SDK)         (External)       │
└─────────────────────────────────────────────────────────────┘
```

---

## Authentication & Headers

Currently, the API **does not require authentication**. Future versions may implement API key-based authentication.

### Recommended Headers

```typescript
const headers = {
  'Content-Type': 'application/json',
  'Accept': 'application/json',
  'Accept-Encoding': 'gzip, deflate', // Server auto-compresses responses
};
```

### Request ID Tracking

Every request automatically receives a unique `X-Request-ID` header that can be used for debugging:

```typescript
apiClient.interceptors.response.use((response) => {
  const requestId = response.headers['x-request-id'];
  console.log(`Request ID: ${requestId}`);
  return response;
});
```

---

## Response Format

### Success Response

All successful responses follow this standard format:

```typescript
interface SuccessResponse<T = any> {
  success: boolean;      // Always true for 2xx responses
  message: string;       // Human-readable message
  data: T;              // Response payload (varies by endpoint)
}
```

**Example:**
```json
{
  "success": true,
  "message": "symbols loaded successfully",
  "data": {
    "exchange": "binance",
    "spot": [...],
    "swap": [...]
  }
}
```

### Error Response

All error responses follow this format:

```typescript
interface ErrorResponse {
  error: string;                          // Error type
  message: string;                        // Human-readable message
  details?: Record<string, any>;         // Additional error details
}
```

**Example:**
```json
{
  "error": "Bad Request",
  "message": "exchange name is required",
  "details": null
}
```

### HTTP Status Codes

| Code | Meaning | Typical Cause |
|------|---------|---------------|
| `200` | OK | Request succeeded |
| `400` | Bad Request | Invalid parameters, missing required fields |
| `404` | Not Found | Resource doesn't exist |
| `429` | Too Many Requests | Rate limit exceeded |
| `500` | Internal Server Error | Server error (not client's fault) |
| `503` | Service Unavailable | Exchange service down |
| `504` | Gateway Timeout | Exchange request timed out |

---

## Error Handling

### Error Type Mapping

```typescript
interface APIError {
  statusCode: number;
  errorType: string;
  message: string;
  details?: any;
}

const mapStatusToErrorType = (status: number): string => {
  const errorMap: Record<number, string> = {
    400: 'ValidationError',
    401: 'UnauthorizedError',
    403: 'ForbiddenError',
    404: 'NotFoundError',
    429: 'RateLimitError',
    500: 'InternalServerError',
    503: 'ServiceUnavailableError',
    504: 'TimeoutError',
  };
  return errorMap[status] || 'UnknownError';
};
```

### Error Handling Hook (React)

```typescript
import { AxiosError } from 'axios';

export const useAPIError = () => {
  const handleError = (error: AxiosError<ErrorResponse>) => {
    const status = error.response?.status || 500;
    const data = error.response?.data;

    const errorInfo = {
      code: status,
      type: mapStatusToErrorType(status),
      message: data?.message || 'An unexpected error occurred',
      details: data?.details,
    };

    switch (status) {
      case 400:
        console.error('Invalid request:', errorInfo.message);
        break;
      case 404:
        console.error('Resource not found:', errorInfo.message);
        break;
      case 429:
        console.error('Rate limit exceeded. Please wait before retrying.');
        break;
      case 503:
      case 504:
        console.error('Exchange service temporarily unavailable');
        break;
      default:
        console.error('Server error:', errorInfo.message);
    }

    return errorInfo;
  };

  return { handleError };
};
```

---

## Core Endpoints

### 1. Health Check Endpoints

#### Get Health Status
**Endpoint:** `GET /healthz`

Used for liveness probes in Kubernetes or basic API availability checks.

**Response:**
```typescript
interface HealthResponse {
  success: boolean;
  message: string;
  data: {
    status: 'ok' | 'error';
    version: string;
    env: 'development' | 'production' | 'staging';
    name: string;
  };
}
```

**Example:**
```bash
curl http://localhost:8080/healthz
```

```json
{
  "success": true,
  "message": "Service is healthy",
  "data": {
    "status": "ok",
    "version": "1.0.0",
    "env": "development",
    "name": "chartwise-api"
  }
}
```

---

#### Get Readiness Status
**Endpoint:** `GET /readyz`

Used for readiness probes in Kubernetes. Indicates if the service is ready to serve traffic.

**Response:**
```typescript
interface ReadinessResponse {
  success: boolean;
  message: string;
  data: {
    ready: boolean;
    database_ready?: boolean;
    cache_ready?: boolean;
    external_services_ready?: boolean;
  };
}
```

**Example:**
```json
{
  "success": true,
  "message": "Service is ready",
  "data": {
    "ready": true
  }
}
```

---

#### Get API Information
**Endpoint:** `GET /api/v1/info`

Retrieves API metadata and version information.

**Response:**
```typescript
interface APIInfoResponse {
  success: boolean;
  message: string;
  data: {
    name: string;
    version: string;
    environment: string;
    api_version: string;
  };
}
```

**Example:**
```bash
curl http://localhost:8080/api/v1/info
```

```json
{
  "success": true,
  "message": "API Information",
  "data": {
    "name": "chartwise-api",
    "version": "1.0.0",
    "environment": "development",
    "api_version": "v1"
  }
}
```

---

### 2. Exchange Endpoints

#### List Available Exchanges
**Endpoint:** `GET /api/v1/exchange`

Returns all cryptocurrency exchanges supported by CCXT library.

**Query Parameters:** None

**Response:**
```typescript
interface ExchangeListResponse {
  success: boolean;
  message: string;
  data: {
    exchanges: Array<{
      id: string;        // Exchange identifier (e.g., 'binance')
      name: string;      // Exchange name
      country?: string;  // Country of origin
      url?: string;      // Official website
    }>;
    total: number;       // Total number of exchanges
  };
}
```

**Example:**
```bash
curl http://localhost:8080/api/v1/exchange
```

```json
{
  "success": true,
  "message": "exchanges loaded successfully",
  "data": {
    "exchanges": [
      {
        "id": "binance",
        "name": "binance"
      },
      {
        "id": "coinbase",
        "name": "coinbase"
      },
      {
        "id": "kraken",
        "name": "kraken"
      }
    ],
    "total": 142
  }
}
```

---

#### Get Exchange Symbols
**Endpoint:** `GET /api/v1/exchange/{exchange}/symbols`

Returns all trading symbols/pairs for a specific exchange.

**Path Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| `exchange` | string | Exchange identifier (e.g., 'binance') |

**Query Parameters:**
| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `type` | string | (all) | Filter by market type: `spot` or `swap` |
| `shortList` | boolean | false | Return minimal data only (faster responses) |

**Response:**
```typescript
interface ExchangeSymbolsResponse {
  success: boolean;
  message: string;
  data: {
    exchange: string;
    spot: MarketSymbol[];     // Spot trading pairs
    swap: MarketSymbol[];     // Perpetual/swap pairs
  };
}

interface MarketSymbol {
  id: string;                // Unique identifier
  symbol: string;           // Trading pair (e.g., 'BTC/USDT')
  base?: string;            // Base currency (e.g., 'BTC')
  quote?: string;           // Quote currency (e.g., 'USDT')
  type?: string;            // Market type ('spot' or 'swap')
  active?: boolean;         // Is symbol active
  // ... additional exchange-specific fields
}
```

**Examples:**

Get all symbols (full data):
```bash
curl "http://localhost:8080/api/v1/exchange/binance/symbols"
```

Get spot markets only (minimal data):
```bash
curl "http://localhost:8080/api/v1/exchange/binance/symbols?type=spot&shortList=true"
```

Get swap markets only:
```bash
curl "http://localhost:8080/api/v1/exchange/binance/symbols?type=swap"
```

**Response Example:**
```json
{
  "success": true,
  "message": "symbols loaded successfully",
  "data": {
    "exchange": "binance",
    "spot": [
      {
        "id": "1000LUNCBUSD",
        "symbol": "1000LUNC/BUSD",
        "base": "1000LUNC",
        "quote": "BUSD",
        "type": "spot",
        "active": true
      },
      {
        "id": "1000SHIBBUSD",
        "symbol": "1000SHIB/BUSD",
        "base": "1000SHIB",
        "quote": "BUSD",
        "type": "spot",
        "active": true
      }
    ],
    "swap": [
      {
        "id": "BTCUSDT",
        "symbol": "BTC/USDT:USDT",
        "base": "BTC",
        "quote": "USDT",
        "type": "swap",
        "active": true
      }
    ]
  }
}
```

**Performance Notes:**
- Full data response can be large (100KB - 1MB depending on exchange)
- Use `shortList=true` for faster responses
- Results are cached for 15 minutes by default
- Alphabetically sorted by base currency for consistency

---

#### Fetch OHLCV (Candlestick) Data
**Endpoint:** `GET /api/v1/exchange/{exchange}/ohlcv`

Fetches historical candlestick data with intelligent lookback to ensure complete data.

**Path Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| `exchange` | string | Exchange identifier (e.g., 'binance') |

**Query Parameters:**
| Parameter | Type | Required | Default | Description |
|-----------|------|----------|---------|-------------|
| `symbol` | string | ✓ | - | Base symbol without pair (e.g., 'BTC', 'ETH') |
| `timeframe` | string | ✓ | - | Candle timeframe |
| `data_count` | integer | ✓ | - | Number of candles to fetch (1-5000) |
| `market_type` | string | | 'spot' | Market type: `spot` or `swap` |

**Supported Timeframes:**
```
1m   - 1 minute
5m   - 5 minutes
15m  - 15 minutes
30m  - 30 minutes
1h   - 1 hour
4h   - 4 hours
1d   - 1 day
1w   - 1 week
1M   - 1 month
```

**Response:**
```typescript
interface OHLCVResponse {
  success: boolean;
  message: string;
  data: {
    exchange: string;
    symbol: string;           // Full symbol (e.g., 'BTC/USDT')
    timeframe: string;        // The requested timeframe
    data_points: OHLCV[];     // Array of candlestick data
    total: number;            // Total candles returned
  };
}

type OHLCV = [
  timestamp: number,          // Unix timestamp in milliseconds
  open: number,               // Opening price
  high: number,               // Highest price in candle
  low: number,                // Lowest price in candle
  close: number,              // Closing price
  volume: number              // Trading volume
];
```

**Examples:**

Fetch 100 daily Bitcoin candles on Binance:
```bash
curl "http://localhost:8080/api/v1/exchange/binance/ohlcv?symbol=BTC&timeframe=1d&data_count=100"
```

Fetch 50 hourly Ethereum candles on swap market:
```bash
curl "http://localhost:8080/api/v1/exchange/binance/ohlcv?symbol=ETH&timeframe=1h&data_count=50&market_type=swap"
```

**Response Example:**
```json
{
  "success": true,
  "message": "OHLCV data fetched successfully",
  "data": {
    "exchange": "binance",
    "symbol": "BTC/USDT",
    "timeframe": "1d",
    "data_points": [
      [1640995200000, 46813.65, 47506, 46813.65, 47505.5, 20000.123],
      [1641081600000, 47505.5, 47845.25, 47505, 47800, 19500.456],
      [1641168000000, 47800, 48500, 47700, 48450.25, 21000.789]
    ],
    "total": 3
  }
}
```

**Important Notes:**
- Data is **not cached** - fresh data is always fetched
- Response time: 500ms - 5000ms depending on data count and exchange
- The API intelligently handles exchange rate limits
- Maximum 5000 candles per request
- Data is sorted chronologically (oldest first)

---

## Data Types & Models

### TypeScript Type Definitions

Create these types in your frontend for type safety:

```typescript
// ============ Response Types ============

export interface APIResponse<T = any> {
  success: boolean;
  message: string;
  data?: T;
  error?: string;
  details?: Record<string, any>;
}

export interface HealthStatus {
  status: 'ok' | 'error';
  version: string;
  env: 'development' | 'production' | 'staging';
  name: string;
}

export interface ReadinessStatus {
  ready: boolean;
  database_ready?: boolean;
  cache_ready?: boolean;
  external_services_ready?: boolean;
}

export interface APIInfo {
  name: string;
  version: string;
  environment: string;
  api_version: string;
}

// ============ Exchange Types ============

export interface Exchange {
  id: string;
  name: string;
  country?: string;
  url?: string;
}

export interface ExchangeListData {
  exchanges: Exchange[];
  total: number;
}

export interface MarketSymbol {
  id: string;
  symbol: string;
  base?: string;
  quote?: string;
  type?: 'spot' | 'swap';
  active?: boolean;
  [key: string]: any; // Additional exchange-specific fields
}

export interface ExchangeSymbols {
  exchange: string;
  spot: MarketSymbol[];
  swap: MarketSymbol[];
}

// ============ OHLCV Types ============

export type OHLCV = [
  timestamp: number,  // milliseconds
  open: number,
  high: number,
  low: number,
  close: number,
  volume: number
];

export interface OHLCVData {
  exchange: string;
  symbol: string;
  timeframe: string;
  data_points: OHLCV[];
  total: number;
}

// ============ Query Parameter Types ============

export interface GetSymbolsParams {
  exchange: string;
  type?: 'spot' | 'swap';
  shortList?: boolean;
}

export interface FetchOHLCVParams {
  exchange: string;
  symbol: string;
  timeframe: '1m' | '5m' | '15m' | '30m' | '1h' | '4h' | '1d' | '1w' | '1M';
  data_count: number;
  market_type?: 'spot' | 'swap';
}

// ============ Error Types ============

export interface APIErrorResponse {
  error: string;
  message: string;
  details?: Record<string, any>;
}

export class APIError extends Error {
  constructor(
    public statusCode: number,
    public errorType: string,
    message: string,
    public details?: any
  ) {
    super(message);
  }
}
```

---

## Code Examples

### Example 1: Using React Query with Tanstack

```typescript
// hooks/useExchanges.ts
import { useQuery } from '@tanstack/react-query';
import apiClient from '@/services/api';
import { ExchangeListData } from '@/types/api';

export const useExchanges = () => {
  return useQuery<ExchangeListData>({
    queryKey: ['exchanges'],
    queryFn: async () => {
      const response = await apiClient.get('/api/v1/exchange');
      return response.data.data;
    },
    staleTime: 15 * 60 * 1000, // 15 minutes
    retry: 3,
  });
};

// Usage in Component
import { useExchanges } from '@/hooks/useExchanges';

function ExchangeSelector() {
  const { data, isLoading, error } = useExchanges();

  if (isLoading) return <div>Loading exchanges...</div>;
  if (error) return <div>Error loading exchanges</div>;

  return (
    <select>
      {data?.exchanges.map((ex) => (
        <option key={ex.id} value={ex.id}>
          {ex.name}
        </option>
      ))}
    </select>
  );
}

export default ExchangeSelector;
```

---

### Example 2: Fetch Exchange Symbols

```typescript
// hooks/useExchangeSymbols.ts
import { useQuery } from '@tanstack/react-query';
import apiClient from '@/services/api';
import { ExchangeSymbols } from '@/types/api';

export const useExchangeSymbols = (exchange: string, marketType?: 'spot' | 'swap', shortList = false) => {
  return useQuery<ExchangeSymbols>({
    queryKey: ['symbols', exchange, marketType, shortList],
    queryFn: async () => {
      const params = new URLSearchParams();
      if (marketType) params.append('type', marketType);
      if (shortList) params.append('shortList', 'true');

      const response = await apiClient.get(
        `/api/v1/exchange/${exchange}/symbols${params.toString() ? '?' + params : ''}`
      );
      return response.data.data;
    },
    staleTime: 15 * 60 * 1000, // 15 minutes - exchange data doesn't change often
    enabled: !!exchange, // Only run when exchange is selected
  });
};

// Usage
function SymbolsList() {
  const [selectedExchange, setSelectedExchange] = useState('binance');
  const [marketType, setMarketType] = useState<'spot' | 'swap'>('spot');
  
  const { data, isLoading } = useExchangeSymbols(selectedExchange, marketType, true);

  return (
    <div>
      {isLoading ? (
        <p>Loading symbols...</p>
      ) : (
        <ul>
          {data?.spot.map((symbol) => (
            <li key={symbol.id}>{symbol.symbol}</li>
          ))}
        </ul>
      )}
    </div>
  );
}
```

---

### Example 3: Fetch OHLCV Data for Chart

```typescript
// hooks/useOHLCV.ts
import { useQuery } from '@tanstack/react-query';
import apiClient from '@/services/api';
import { OHLCVData, FetchOHLCVParams } from '@/types/api';

export const useOHLCV = (params: FetchOHLCVParams) => {
  return useQuery<OHLCVData>({
    queryKey: ['ohlcv', params.exchange, params.symbol, params.timeframe, params.data_count],
    queryFn: async () => {
      const queryParams = new URLSearchParams({
        symbol: params.symbol,
        timeframe: params.timeframe,
        data_count: params.data_count.toString(),
        ...(params.market_type && { market_type: params.market_type }),
      });

      const response = await apiClient.get(
        `/api/v1/exchange/${params.exchange}/ohlcv?${queryParams}`
      );
      return response.data.data;
    },
    staleTime: 0, // Don't cache OHLCV data - always fresh
    refetchInterval: 60000, // Refetch every 60 seconds
    retry: 2,
  });
};

// Usage with a charting library (e.g., TradingView Lightweight Charts)
function PriceChart() {
  const [exchange, setExchange] = useState('binance');
  const [symbol, setSymbol] = useState('BTC');
  const [timeframe, setTimeframe] = useState<'1h' | '1d'>('1d');

  const { data: ohlcv, isLoading, error } = useOHLCV({
    exchange,
    symbol,
    timeframe,
    data_count: 100,
  });

  useEffect(() => {
    if (ohlcv?.data_points) {
      // Transform data for your chart library
      const chartData = ohlcv.data_points.map(([time, open, high, low, close, volume]) => ({
        time: Math.floor(time / 1000), // Convert to seconds for most chart libs
        open,
        high,
        low,
        close,
        volume,
      }));

      // Update chart with chartData
      console.log('Chart data:', chartData);
    }
  }, [ohlcv]);

  return (
    <div>
      {isLoading && <p>Loading chart data...</p>}
      {error && <p>Error loading chart</p>}
      <canvas ref={chartRef} />
    </div>
  );
}

export default PriceChart;
```

---

### Example 4: Comprehensive API Service

```typescript
// services/chartWiseAPI.ts
import axios, { AxiosInstance, AxiosError } from 'axios';
import {
  ExchangeListData,
  ExchangeSymbols,
  OHLCVData,
  FetchOHLCVParams,
  APIError,
} from '@/types/api';

class ChartWiseAPI {
  private client: AxiosInstance;

  constructor(baseURL: string = process.env.REACT_APP_API_URL || 'http://localhost:8080') {
    this.client = axios.create({
      baseURL,
      timeout: 30000,
      headers: {
        'Content-Type': 'application/json',
      },
    });

    this.setupInterceptors();
  }

  private setupInterceptors() {
    // Request interceptor
    this.client.interceptors.request.use((config) => {
      console.debug(`API Request: ${config.method?.toUpperCase()} ${config.url}`);
      return config;
    });

    // Response interceptor
    this.client.interceptors.response.use(
      (response) => response,
      (error: AxiosError) => {
        const status = error.response?.status || 500;
        const data = error.response?.data as any;

        const apiError = new APIError(
          status,
          data?.error || 'UnknownError',
          data?.message || error.message,
          data?.details
        );

        console.error('API Error:', {
          status,
          error: data?.error,
          message: data?.message,
          url: error.config?.url,
        });

        return Promise.reject(apiError);
      }
    );
  }

  // Health endpoints
  async getHealth() {
    const response = await this.client.get('/healthz');
    return response.data.data;
  }

  async getReadiness() {
    const response = await this.client.get('/readyz');
    return response.data.data;
  }

  async getInfo() {
    const response = await this.client.get('/api/v1/info');
    return response.data.data;
  }

  // Exchange endpoints
  async getExchanges(): Promise<ExchangeListData> {
    const response = await this.client.get('/api/v1/exchange');
    return response.data.data;
  }

  async getSymbols(
    exchange: string,
    type?: 'spot' | 'swap',
    shortList = false
  ): Promise<ExchangeSymbols> {
    const params = new URLSearchParams();
    if (type) params.append('type', type);
    if (shortList) params.append('shortList', 'true');

    const url = `/api/v1/exchange/${exchange}/symbols${params.toString() ? '?' + params : ''}`;
    const response = await this.client.get(url);
    return response.data.data;
  }

  async getOHLCV(params: FetchOHLCVParams): Promise<OHLCVData> {
    const queryParams = new URLSearchParams({
      symbol: params.symbol,
      timeframe: params.timeframe,
      data_count: params.data_count.toString(),
      ...(params.market_type && { market_type: params.market_type }),
    });

    const response = await this.client.get(
      `/api/v1/exchange/${params.exchange}/ohlcv?${queryParams}`
    );
    return response.data.data;
  }
}

export default new ChartWiseAPI();
```

---

### Example 5: Error Boundary with API Error Handling

```typescript
// components/APIErrorBoundary.tsx
import React, { ReactNode } from 'react';
import { APIError } from '@/types/api';

interface Props {
  children: ReactNode;
}

interface State {
  error: APIError | null;
}

class APIErrorBoundary extends React.Component<Props, State> {
  constructor(props: Props) {
    super(props);
    this.state = { error: null };
  }

  static getDerivedStateFromError(error: APIError): State {
    return { error };
  }

  componentDidCatch(error: APIError) {
    console.error('API Error caught:', error);
  }

  render() {
    if (this.state.error) {
      return (
        <div className="error-container" role="alert">
          <h2>Something went wrong</h2>
          <p><strong>Error:</strong> {this.state.error.errorType}</p>
          <p><strong>Status:</strong> {this.state.error.statusCode}</p>
          <p><strong>Message:</strong> {this.state.error.message}</p>

          {this.state.error.statusCode === 429 && (
            <p className="warning">Rate limit exceeded. Please wait before retrying.</p>
          )}

          {(this.state.error.statusCode === 503 || this.state.error.statusCode === 504) && (
            <p className="warning">Exchange service is temporarily unavailable.</p>
          )}

          <button onClick={() => window.location.reload()}>Reload Page</button>
        </div>
      );
    }

    return this.props.children;
  }
}

export default APIErrorBoundary;
```

---

## Performance & Best Practices

### 1. Caching Strategy

```typescript
// Recommended cache durations
const CACHE_DURATIONS = {
  EXCHANGES: 24 * 60 * 60 * 1000,        // 24 hours - rarely changes
  SYMBOLS: 15 * 60 * 1000,                // 15 minutes - occasionally changes
  OHLCV: 0,                               // No caching - always fresh data
  HEALTH: 30 * 1000,                     // 30 seconds
};
```

### 2. Request Optimization

```typescript
// ❌ Bad: Making separate requests for each symbol
async function loadCharts(exchanges: string[]) {
  const requests = exchanges.map(ex => 
    apiClient.get(`/api/v1/exchange/${ex}/symbols`)
  );
  await Promise.all(requests); // Sequential requests
}

// ✅ Good: Using React Query with proper caching
const { data: symbolsA } = useExchangeSymbols('binance');
const { data: symbolsB } = useExchangeSymbols('coinbase');
// React Query automatically dedupes requests
```

### 3. Parallel Data Fetching

```typescript
// Use Promise.all() for independent requests
async function loadDashboard(exchange: string) {
  const [symbols, ohlcv] = await Promise.all([
    apiClient.get(`/api/v1/exchange/${exchange}/symbols?shortList=true`),
    apiClient.get(`/api/v1/exchange/${exchange}/ohlcv?symbol=BTC&timeframe=1d&data_count=30`)
  ]);
  
  return {
    symbols: symbols.data.data,
    ohlcv: ohlcv.data.data,
  };
}
```

### 4. Pagination Pattern

Currently, all endpoints return complete datasets. If pagination is needed in the future:

```typescript
interface PaginatedResponse<T> {
  success: boolean;
  data: T[];
  pagination: {
    page: number;
    page_size: number;
    total: number;
    total_pages: number;
  };
}
```

### 5. Lazy Loading Strategy

```typescript
// Load exchange list immediately
const exchanges = useExchanges();

// Load symbols only when user selects exchange
const [selectedExchange, setSelectedExchange] = useState<string | null>(null);
const symbols = useExchangeSymbols(selectedExchange!, {
  enabled: !!selectedExchange, // Only run when selected
});

// Load OHLCV only when user selects symbol
const [selectedSymbol, setSelectedSymbol] = useState<string | null>(null);
const ohlcv = useOHLCV(selectedSymbol!, {
  enabled: !!selectedSymbol,
});
```

---

## Rate Limiting & Throttling

### Server-Side Rate Limiting

The API enforces rate limiting:

- **Default RPS:** 100 requests per second
- **Burst Capacity:** 200 requests
- **Behavior:** Returns `429 Too Many Requests` when exceeded

### Client-Side Handling

```typescript
// Exponential backoff retry strategy
const retryWithBackoff = async (
  fn: () => Promise<any>,
  maxRetries = 3,
  initialDelayMs = 1000
): Promise<any> => {
  for (let attempt = 0; attempt < maxRetries; attempt++) {
    try {
      return await fn();
    } catch (error) {
      if (error instanceof APIError && error.statusCode === 429) {
        const delayMs = initialDelayMs * Math.pow(2, attempt);
        console.log(`Rate limited. Retrying in ${delayMs}ms...`);
        await new Promise(resolve => setTimeout(resolve, delayMs));
        continue;
      }
      throw error;
    }
  }
};

// Usage
const data = await retryWithBackoff(() => 
  apiClient.get('/api/v1/exchange/binance/symbols')
);
```

### React Query Retry Configuration

```typescript
const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: (failureCount, error) => {
        // Don't retry 4xx errors (except 429)
        if (error instanceof APIError) {
          if (error.statusCode === 429) {
            return failureCount < 3; // Retry rate limit errors
          }
          if (error.statusCode >= 400 && error.statusCode < 500) {
            return false; // Don't retry client errors
          }
        }
        return failureCount < 1; // Retry once for server errors
      },
      retryDelay: (attemptIndex) => Math.min(1000 * 2 ** attemptIndex, 30000),
    },
  },
});
```

---

## CORS Configuration

### Allowed Origins

The API allows requests from:
- `http://localhost:3000` (Development)
- `http://localhost:5173` (Vite development)
- `https://*.chartwise.com` (Production)

### Allowed Methods

```
GET, POST, PUT, DELETE, PATCH, OPTIONS
```

### Allowed Headers

```
Content-Type, Authorization, X-Requested-With
```

### Preflight Requests

Browsers automatically send `OPTIONS` requests before complex requests. The API handles these transparently.

### Testing CORS

```bash
curl -X OPTIONS http://localhost:8080/api/v1/exchange \
  -H "Origin: http://localhost:3000" \
  -H "Access-Control-Request-Method: GET" \
  -v
```

---

## Troubleshooting

### Common Issues & Solutions

#### 1. **"Cannot reach API" or Connection Refused**

```typescript
// Check API health first
async function diagnoseConnection() {
  try {
    const health = await apiClient.get('/healthz');
    console.log('✓ API is running:', health.data);
  } catch (error) {
    console.error('✗ API is not responding');
    console.error('  - Check if API server is running');
    console.error('  - Check API URL in .env');
    console.error('  - Check network connectivity');
  }
}
```

**Solutions:**
- Ensure API server is running: `go run ./cmd/api/main.go`
- Verify API URL in `.env`: `REACT_APP_API_URL=http://localhost:8080`
- Check firewall/network settings
- Try connecting via `curl http://localhost:8080/healthz`

---

#### 2. **"Invalid exchange" Error**

```json
{
  "error": "Bad Request",
  "message": "invalid exchange: myexchange"
}
```

**Solution:**
- Exchange names are case-sensitive
- Must be valid CCXT exchange identifier
- Check available exchanges first: `GET /api/v1/exchange`

---

#### 3. **"429 Too Many Requests"**

**Solution:**
- Implement exponential backoff (see Rate Limiting section)
- Don't fetch same data multiple times - use caching
- Combine requests using `Promise.all()`
- Wait before retrying

---

#### 4. **"503 Service Unavailable"**

```json
{
  "error": "Service Unavailable",
  "message": "exchange service unavailable"
}
```

**Cause:** Exchange API is temporarily down

**Solution:**
- Show user a friendly message
- Retry after 30-60 seconds
- Implement fallback UI with cached data if available

---

#### 5. **"504 Gateway Timeout"**

**Cause:** Exchange request took too long (>30 seconds)

**Solution:**
- Reduce `data_count` parameter
- Use shorter `timeframe`
- Retry with exponential backoff
- Consider fetching fewer candles more frequently

---

#### 6. **CORS Errors in Browser Console**

```
Access to XMLHttpRequest at 'http://localhost:8080/api/v1/exchange' from origin 
'http://localhost:3000' has been blocked by CORS policy
```

**Solution:**
- Add your frontend origin to `CORS_ALLOWED_ORIGINS` in API config
- Or ensure API is accessible on same domain
- Check browser console for exact error

---

### Debug Logging

Enable detailed logging:

```typescript
// Enable axios request/response logging
apiClient.interceptors.request.use((config) => {
  console.group(`🔵 API Request: ${config.method?.toUpperCase()} ${config.url}`);
  console.log('Headers:', config.headers);
  console.log('Params:', config.params);
  console.log('Data:', config.data);
  console.groupEnd();
  return config;
});

apiClient.interceptors.response.use(
  (response) => {
    console.group(`🟢 API Response: ${response.status}`);
    console.log('Data:', response.data);
    console.log('Headers:', response.headers);
    console.groupEnd();
    return response;
  },
  (error) => {
    console.group(`🔴 API Error`);
    console.error('Status:', error.response?.status);
    console.error('Error:', error.response?.data);
    console.error('Message:', error.message);
    console.groupEnd();
    return Promise.reject(error);
  }
);
```

### Health Check Monitoring

Implement a connection monitor:

```typescript
export const useAPIHealth = () => {
  return useQuery({
    queryKey: ['api-health'],
    queryFn: async () => {
      const response = await apiClient.get('/healthz');
      return response.data.data;
    },
    refetchInterval: 30000, // Check every 30 seconds
    retry: false,
  });
};

// Usage
function ConnectionStatus() {
  const health = useAPIHealth();

  return (
    <div>
      {health.isLoading && <span>Checking connection...</span>}
      {health.data && <span style={{ color: 'green' }}>✓ Connected</span>}
      {health.error && <span style={{ color: 'red' }}>✗ Disconnected</span>}
    </div>
  );
}
```

---

## Environment Configuration

### Development (.env.local)

```bash
REACT_APP_API_URL=http://localhost:8080
REACT_APP_DEBUG=true
```

### Production (.env.production)

```bash
REACT_APP_API_URL=https://api.chartwise.com
REACT_APP_DEBUG=false
```

### Testing (.env.test)

```bash
REACT_APP_API_URL=http://localhost:8080
REACT_APP_DEBUG=true
```

---

## Support & Feedback

For questions or issues:

1. Check this documentation
2. Review code examples
3. Check API health: `GET /healthz`
4. Enable debug logging
5. Contact API maintainers

---

## Changelog

### Version 1.0.0 (January 2, 2026)
- Initial API documentation
- Health check endpoints
- Exchange listing endpoint
- Exchange symbols endpoint
- OHLCV data fetching
- Comprehensive code examples
- Rate limiting documentation
- CORS configuration guide

---

## Quick Reference Table

| Endpoint | Method | Purpose | Cache |
|----------|--------|---------|-------|
| `/healthz` | GET | API health check | 30s |
| `/readyz` | GET | API readiness | 30s |
| `/api/v1/info` | GET | API metadata | 1h |
| `/api/v1/exchange` | GET | List exchanges | 24h |
| `/api/v1/exchange/{id}/symbols` | GET | Exchange symbols | 15m |
| `/api/v1/exchange/{id}/ohlcv` | GET | Candlestick data | None |

---

**Last Updated:** January 2, 2026  
**Next Review:** January 9, 2026
