import pluginVue from "eslint-plugin-vue";
import globals from "globals";

// Only rules that catch real mistakes. Formatting is left to the author.
export default [
  { ignores: ["dist/**", "node_modules/**"] },
  ...pluginVue.configs["flat/essential"],
  {
    files: ["**/*.{js,vue}"],
    languageOptions: { ecmaVersion: "latest", sourceType: "module", globals: globals.browser },
    rules: {
      "no-undef": "error",
      "no-dupe-keys": "error",
      "no-unreachable": "error",
      "no-const-assign": "error",
      "no-import-assign": "error",
      "vue/multi-word-component-names": "off",
    },
  },
  { files: ["*.config.js"], languageOptions: { globals: globals.node } },
];
