export default {
  branches: ['main'],
  tagFormat: 'v${version}',
  plugins: [
    './analyzer.mjs',
    '@semantic-release/release-notes-generator',
    [
      '@semantic-release/github',
      {
        successComment: false,
        failComment: false,
      },
    ],
  ],
};
