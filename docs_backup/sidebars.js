/** @type {import('@docusaurus/plugin-content-docs').SidebarsConfig} */
const sidebars = {
  docs: [
    'intro',
    'getting-started',
    'architecture',
    {
      type: 'category',
      label: 'API Reference',
      link: {
        type: 'generated-index',
        title: 'API Endpoints',
        description: 'Complete reference for all available API endpoints',
      },
      items: [
        'api/authentication',
        'api/users',
        'api/workflows',
      ],
    },
    'deployment',
    'troubleshooting',
  ],
};

module.exports = sidebars;
