{
  [name]: {
    apiVersion: 'tanka.dev/v1alpha1',
    kind: 'Environment',
    metadata: { name: name },
    spec: {
      apiServer: 'https://localhost',
      namespace: 'default',
    },
    data: {
      apiVersion: 'v1',
      kind: 'ConfigMap',
      metadata: { name: 'config' },
    },
  }
  for name in [
    'abc/victoriametrics',
    'abc/victoriametrics-agent',
    'def/prometheus',
    'abc/prometheus',
    'prometheus-agent',
    'abc/prometheus-agent',
  ]
}
