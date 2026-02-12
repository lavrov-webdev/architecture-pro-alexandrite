require('./tracing');
const http = require('http');

const PORT = 8080;

const server = http.createServer(async (req, res) => {
    const orderId = req.url.split('/')[1];
    // OpenTelemetry автоматически добавляет заголовки traceparent/tracestate
    const strData = await fetch(`http://service-a:8080/${orderId}`).then(res => res.text());
    console.log(Number(req.url.split('/')[1]));
    console.log(Number(strData));
    res.writeHead(200, {'Content-Type': 'text/plain'});
    res.end('Hello from service-b!\n');
});


function main() {
    server.listen(PORT, () => {
        console.log(`Server running on port ${PORT}`);
    });
}

main();
