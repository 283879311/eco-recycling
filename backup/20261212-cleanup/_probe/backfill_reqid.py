import io

p = '/home/hp/go-admin/backend/app/biz/service/admin_service.go'
s = io.open(p, encoding='utf-8').read()

# 1) CreateOrder：旧前端只传 driverId 时回填
old1 = '''func (e *AdminService) CreateOrder(req *dto.CreateOrderReq, createBy int) (*models.BizOrder, error) {
	if req.StaffId <= 0 {'''
new1 = '''func (e *AdminService) CreateOrder(req *dto.CreateOrderReq, createBy int) (*models.BizOrder, error) {
	// 过渡期：旧后台页面仍只传 driverId，回填一次，旧字段删掉后整段删除。
	if req.StaffId <= 0 {
		req.StaffId = req.DriverId
	}
	if req.StaffId <= 0 {'''

# 2) UpdateOrder：同上
old2 = '''func (e *AdminService) UpdateOrder(id int64, req *dto.UpdateOrderReq, op dto.OperatorInfo, p *actions.DataPermission) error {
	var old models.BizOrder'''
new2 = '''func (e *AdminService) UpdateOrder(id int64, req *dto.UpdateOrderReq, op dto.OperatorInfo, p *actions.DataPermission) error {
	// 过渡期：旧后台页面仍只传 driverId，回填一次，旧字段删掉后整段删除。
	if req.StaffId <= 0 {
		req.StaffId = req.DriverId
	}
	var old models.BizOrder'''

for old, new in ((old1, new1), (old2, new2)):
    n = s.count(old)
    if n != 1:
        raise SystemExit('match %d for %r' % (n, old[:60]))
    s = s.replace(old, new)

io.open(p, 'w', encoding='utf-8').write(s)
print('ok backfill')
