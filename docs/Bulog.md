**Bulog** is module to create Log easier and pretty with JSON format. With this format Log can be analyzed more and easy to create aggregation log.

## Log Level
| Method | Level | Description|
|---------|------|-------------|
| Kabarin | Info | create log as info |
| Awas | Warning | create log as Warning |
| Kacau | Error | create log as Error | 
| Dolog | Debug | create log as debug | 

Output example:
```
{"level":"Info","message":"Give info to user","usage":80,"timestamp":"2026-01-09T11:37:23.392Z"}
{"level":"Warning","message":"CPU usage has been exceeded","usage":90,"timestamp":"2026-01-09T11:37:23.398Z"}
{"level":"Error","message":"No disk space available","usage":100,"timestamp":"2026-01-09T11:37:23.398Z"}
```