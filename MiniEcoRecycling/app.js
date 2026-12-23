const config = require('./config.js');

App({
    globalData: {
        appName: 'MiniEcoRecycling',
        config,
    },
    onLaunch() {
        // 初始化阶段不做自动登录，避免未配置后端地址时产生无意义请求。
        // 后续如需全局登录态恢复，可在此读取 token 并校验有效性。
    },
});
