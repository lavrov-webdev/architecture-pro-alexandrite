1. Number of dead-letter-exchange letters in RabbitMQ + возможные метки: причина попадания в dead-letter-exchange
2. Number of message in flight in RabbitMQ +
3. Number of requests (RPS) for internet shop API + возможные метки: путь запроса
4. Number of requests (RPS) for CRM API + возможные метки: путь запроса
5. Number of requests (RPS) for MES API + возможные метки: путь запроса
6. Number of requests (RPS) per user for internet shop API (если появится проблема с DDoS, то можно добавить, но сейчас не актуально)
7. Number of requests (RPS) per user for CRM API (если появится проблема с DDoS, то можно добавить, но сейчас не актуально)
8. Number of requests (RPS) per user for MES API (если появится проблема с DDoS, то можно добавить, но сейчас не актуально)
9. CPU % for shop API -
10. CPU % for CRM API -
11. CPU % for MES API + 
12. Memory Utilisation for shop API -
13. Memory Utilisation for CRM API -
14. Memory Utilisation for MES API +
15. Memory Utilisation for shop db instance +
16. Memory Utilisation for MES db instance +
17. Number of connections for shop db instance - (тут не ожидается большого числа коннектов, так как подключаться будут только приложения)
18. Number of connections for MES db instance - (тут не ожидается большого числа коннектов, так как подключаться будут только приложения)
19. Response time (latency) for shop API + возможные метки: путь запроса
20. Response time (latency) for CRM API + возможные метки: путь запроса
21. Response time (latency) for MES API + возможные метки: путь запроса
22. Size of S3 storage (хранение 3d моделей может занять много места, возможно в будущем нам потребуется эта метрика, но не сейчас)
23. Size of shop db instance + (но лучше показывать не просто size, а utilization)
24. Size of MES db instance + (но лучше показывать не просто size, а utilization)
25. Number of HTTP 200 for shop API -
26. Number of HTTP 200 for CRM API -
27. Number of HTTP 200 for MES API -
28. Number of HTTP 500 for shop API + возможные метки: код ответа
29. Number of HTTP 500 for CRM API + возможные метки: код ответа
30. Number of HTTP 500 for MES API + возможные метки: код ответа
31. Number of simultanious sessions for shop API -
32. Number of simultanious sessions for CRM API -
33. Number of simultanious sessions for MES API + (если мы действительно долго держим коннект, то эта метрика нам это покажет) возможные метки: путь запроса
34. Kb tranferred (received) for shop API -
35. Kb tranferred (received) for CRM API -
36. Kb tranferred (received) for MES API -
37. Kb provided (sent) for shop API -
38. Kb provided (sent) for CRM API -
39. Kb provided (sent) for MES API -