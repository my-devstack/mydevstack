import type { Meta, StoryObj } from '@storybook/vue3'
import OpenApiViewer from './OpenApiViewer.vue'
import type { OpenApiDocument } from './openapiSpec'

const sampleSpec: OpenApiDocument = {
  openapi: '3.0.0',
  info: {
    title: 'MyDevStack AWS Proxy API',
    version: '1.0.0',
    description: 'Local AWS proxy REST endpoints exposed by MyDevStack.',
  },
  tags: [
    { name: 's3', description: 'S3 buckets and objects' },
    { name: 'lambda', description: 'Lambda functions' },
  ],
  paths: {
    '/s3/buckets': {
      get: {
        tags: ['s3'],
        operationId: 's3ListBuckets',
        summary: 'List S3 buckets',
        responses: {
          '200': {
            description: 'Buckets',
            content: {
              'application/json': {
                schema: {
                  type: 'array',
                  items: { $ref: '#/components/schemas/S3Bucket' },
                },
              },
            },
          },
        },
      },
    },
  },
  components: {
    schemas: {
      S3Bucket: {
        type: 'object',
        properties: {
          Name: { type: 'string' },
        },
      },
    },
  },
}

const pendingLoader = () => new Promise<never>(() => {})

const meta = {
  title: 'API/OpenApiViewer',
  component: OpenApiViewer,
  tags: ['autodocs'],
  args: {
    spec: sampleSpec,
    parseError: null,
    dark: false,
  },
} satisfies Meta<typeof OpenApiViewer>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {}

export const Loading: Story = {
  args: {
    loadRapidoc: pendingLoader,
  },
}

export const Dark: Story = {
  args: {
    dark: true,
  },
}

export const Error: Story = {
  args: {
    spec: null,
    parseError: 'Failed to parse OpenAPI YAML: unexpected end of the stream.',
  },
}
