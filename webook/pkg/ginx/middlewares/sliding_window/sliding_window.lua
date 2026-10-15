-- sliding_window.lua
local window = tonumber(ARGV[1])
local threshold = tonumber(ARGV[2])
local now = tonumber(ARGV[3])
local min = now - window

-- 1. 清理窗口外的旧请求
redis.call('ZREMRANGEBYSCORE', KEYS[1], '-inf', min)

-- 2. 统计当前窗口内请求数
local cnt = redis.call('ZCOUNT', KEYS[1], min, '+inf')

if cnt >= threshold then
    return 0
else
    -- 3. 用自增序列保证 member 唯一
    local seq = redis.call('INCR', KEYS[1] .. ':seq')
    redis.call('ZADD', KEYS[1], now, now .. '-' .. seq)
    redis.call('PEXPIRE', KEYS[1], window)
    return 1
end