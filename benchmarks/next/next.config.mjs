export default {
  devIndicators: false,
  async rewrites() {
    return [{ source: "/address", destination: "http://127.0.0.1:18761/" }];
  },
};
