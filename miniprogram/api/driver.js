/**
 * 旧入口，保留文件名以免历史引用断掉。
 *
 * 实现已迁到 api/staff.js（PREFIX=/app/staff）。后端同时挂着 /app/driver
 * 与 /app/staff 两套前缀，所以即使有页面还 require 本文件，请求也能通。
 * 全部页面切完之后删除本文件。
 */
module.exports = require('./staff.js');
