const pHome = {
  template: `
    <div>
      <p>This is Home page</p>
      <f-key-value></f-key-value>
    </div>
  `,
  data() {
    return {
      count: 0
    };
  },
      components: {
        'f-key-value': fKeyValue
      },
  methods: {
    increment() {
      this.count++;
    }
  }
};