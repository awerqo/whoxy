# Whoxy
Tool for reverse whois recon
https://www.whoxy.com/

Optimized API querying — incorrect total_pages values in 
Whoxy’s API sometimes returns an inflated "total_pages" value.
For example, a query for "Google LLC" shows "total_pages" greater than 100, but attempting to request even page 50 results in an API error

To handle this, the tool queries pages sequentially until the first error and deduplicates the collected results

## Installation
```aiignore
go install https://github.com/awerqo/whoxy@latest
export WHOXY_APIKEY="YOU_API_KEY"
```

```aiignore
Usage:
  whoxy <query> -mode
  tool authodetect company / email mode based on '@' in query

  avalible modes:
    -c (company)
    -e (email)
    -n (name)
    -k (keyword)

Examples:
  whoxy "Acme Corporation"
  whoxy dns@example.com
  whoxy "Keyword" -k
  whoxy -k "Keyword"
```
```aiignore
Usage as pkg:
    whoxy := NewWhoxy(apiKey, query, mode)
    domains, err := whoxy.GetDomains(ctx)
```

---
# Thanks
 * https://github.com/MilindPurswani/whoxyrm
 * https://www.youtube.com/watch?v=gIz_yn0Uvb8