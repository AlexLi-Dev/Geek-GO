-- KEYS[1]: code:业务:手机号
-- ARGV[1]: 用户输入的验证码
local key = KEYS[1]
local cntKey = key..":cnt"
local expectedCode = ARGV[1]

-- 1. 检查是否还有尝试次数
local cnt = tonumber(redis.call("get", cntKey))
if cnt == nil or cnt <= 0 then
    return -1 -- 次数用尽
end

-- 2. 获取正确的验证码
local correctCode = redis.call("get", key)
if not correctCode then
    return -2 -- 验证码已过期（不存在）
end

-- 3. 比对
if correctCode == expectedCode then
    redis.call("del", key)
    redis.call("del", cntKey)
    return 1 -- 验证成功
else
    redis.call("decr", cntKey)
    return 0 -- 验证失败
end