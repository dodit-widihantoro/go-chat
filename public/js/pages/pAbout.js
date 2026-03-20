const pAbout = {
  template: `
    <div>
      <p>This is Home about</p>
    </div>
  `,
  data() {
    return {
      count: 0
    };
  },
  methods: {
    increment() {
      this.count++;
    }
  }
};