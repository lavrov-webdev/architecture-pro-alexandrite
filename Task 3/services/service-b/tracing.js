const { NodeSDK } = require('@opentelemetry/sdk-node');
const { OTLPTraceExporter } = require('@opentelemetry/exporter-trace-otlp-http');
const { HttpInstrumentation } = require('@opentelemetry/instrumentation-http');

const sdk = new NodeSDK({
    resource: new Resource({
        'service.name': 'service-b',
    }),
    traceExporter: new OTLPTraceExporter({
        url: process.env.OTEL_EXPORTER_OTLP_ENDPOINT || 'http://simplest-collector:4318/v1/traces',
    }),
    instrumentations: [
        new HttpInstrumentation(),
    ],
});

sdk.start();

process.on('SIGTERM', () => {
    sdk.shutdown().then(() => process.exit(0));
});
