import type { Meta, StoryObj } from '@storybook/vue3';
import S3VersionsList from './S3VersionsList.vue';

const meta: Meta<typeof S3VersionsList> = {
  title: 'Services/S3/VersionsList',
  component: S3VersionsList,
  tags: ['autodocs'],
  args: { bucketName: 'my-bucket' }
};

export default meta;
type Story = StoryObj<typeof meta>;

const mockVersions = [
  {
    Key: 'report.txt',
    VersionId: 'v2-version-id',
    IsLatest: true,
    LastModified: '2024-01-15T10:00:00Z',
    ETag: 'etag2',
    Size: 1024,
    StorageClass: 'STANDARD'
  },
  {
    Key: 'report.txt',
    VersionId: 'v1-version-id',
    IsLatest: false,
    LastModified: '2024-01-14T09:00:00Z',
    ETag: 'etag1',
    Size: 512,
    StorageClass: 'STANDARD'
  }
];

const mockDeleteMarkers = [
  {
    Key: 'deleted.txt',
    VersionId: 'dm-version-id',
    IsLatest: true,
    LastModified: '2024-01-13T08:00:00Z'
  }
];

export const Default: Story = {
  args: {
    versions: mockVersions,
    deleteMarkers: [],
    prefixes: [],
    currentPrefix: '',
    bucketName: 'my-bucket',
    loading: false
  },
  render: (args) => ({
    components: { S3VersionsList },
    setup: () => ({ args }),
    template: '<div class="h-96"><S3VersionsList v-bind="args" /></div>'
  })
};

export const Loading: Story = {
  args: {
    versions: [],
    deleteMarkers: [],
    prefixes: [],
    currentPrefix: '',
    bucketName: 'my-bucket',
    loading: true
  },
  render: (args) => ({
    components: { S3VersionsList },
    setup: () => ({ args }),
    template: '<div class="h-96"><S3VersionsList v-bind="args" /></div>'
  })
};

export const Empty: Story = {
  args: {
    versions: [],
    deleteMarkers: [],
    prefixes: [],
    currentPrefix: '',
    bucketName: 'my-bucket',
    loading: false
  },
  render: (args) => ({
    components: { S3VersionsList },
    setup: () => ({ args }),
    template: '<div class="h-96"><S3VersionsList v-bind="args" /></div>'
  })
};

export const Error: Story = {
  args: {
    versions: [],
    deleteMarkers: [],
    prefixes: [],
    currentPrefix: '',
    bucketName: 'my-bucket',
    loading: false,
    error: 'Failed to load object versions: Access Denied'
  },
  render: (args) => ({
    components: { S3VersionsList },
    setup: () => ({ args }),
    template: '<div class="h-96"><S3VersionsList v-bind="args" /></div>'
  })
};

export const DeleteMarker: Story = {
  args: {
    versions: mockVersions,
    deleteMarkers: mockDeleteMarkers,
    prefixes: [],
    currentPrefix: '',
    bucketName: 'my-bucket',
    loading: false
  },
  render: (args) => ({
    components: { S3VersionsList },
    setup: () => ({ args }),
    template: '<div class="h-96"><S3VersionsList v-bind="args" /></div>'
  })
};

export const WithFolders: Story = {
  args: {
    versions: [
      {
        Key: 'folder/data.txt',
        VersionId: 'v-folder-1',
        IsLatest: true,
        LastModified: '2024-01-15T10:00:00Z',
        ETag: 'etag',
        Size: 2048,
        StorageClass: 'STANDARD'
      }
    ],
    deleteMarkers: [],
    prefixes: ['folder/', 'other/'],
    currentPrefix: '',
    bucketName: 'my-bucket',
    loading: false
  },
  render: (args) => ({
    components: { S3VersionsList },
    setup: () => ({ args }),
    template: '<div class="h-96"><S3VersionsList v-bind="args" /></div>'
  })
};

export const Paginated: Story = {
  args: {
    versions: mockVersions,
    deleteMarkers: [],
    prefixes: [],
    currentPrefix: '',
    bucketName: 'my-bucket',
    loading: false,
    isTruncated: true,
    page: 2,
    hasPrevious: true,
    hasNext: true
  },
  render: (args) => ({
    components: { S3VersionsList },
    setup: () => ({ args }),
    template: '<div class="h-96"><S3VersionsList v-bind="args" /></div>'
  })
};
