/** @type {import('@docusaurus/plugin-content-docs').SidebarsConfig} */
const sidebars = {
  docs: [
    'getting-started',
    'intro',
    'architecture',
    {
      type: 'category',
      label: 'Справочник API',
      link: {
        type: 'generated-index',
        title: 'Эндпоинты API',
        description: 'Полный справочник по всем доступным эндпоинтам API',
      },
      items: [
        'api/authentication',
        'api/workflows',
      ],
    },
    'deployment',
    'troubleshooting',
  ],
};

module.exports = sidebars;
