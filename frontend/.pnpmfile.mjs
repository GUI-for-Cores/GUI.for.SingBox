export const hooks = {
  readPackage(pkg) {
    // Keep the TypeScript 6 compiler API local to typescript-eslint v8.
    if (
      (pkg.name === 'typescript-eslint' || pkg.name.startsWith('@typescript-eslint/')) &&
      pkg.version.startsWith('8.') &&
      pkg.peerDependencies?.typescript
    ) {
      delete pkg.peerDependencies.typescript
      pkg.dependencies = { ...pkg.dependencies, typescript: '6.0.3' }
    }
    return pkg
  },
}
