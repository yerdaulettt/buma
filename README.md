# Buma

## Architecture
<img width="700" height="350" alt="arch" src="https://github.com/user-attachments/assets/b91892c3-e838-44a4-9c32-341da885e111" />


## Optimization
Before optimization backend communicated directly with S3 and there was dual write problem. Also there were no circuit breakers to stop sending requests to failed service and it also took long time to answer for failed requests. This is results before optimizations:
<img width="1200" height="625" alt="base" src="https://github.com/user-attachments/assets/066cd17a-eca0-4ec1-bec9-73db1a2b818a" />

After using asynchronous communication with RabbitMQ dual write problem was solved and requests were faster, because it only goes to PostgreSQL directly and events are published later. Besides, circuit breaker was used to stop sending requests to failed service and this is results after optimization:
<img width="1200" height="625" alt="index2" src="https://github.com/user-attachments/assets/ca42a8a9-7d37-4d13-9028-a2b556f014a3" />


## Tech stack

- Go
- Postgres
- S3
- Redis
- Docker
- Golang-migrate
