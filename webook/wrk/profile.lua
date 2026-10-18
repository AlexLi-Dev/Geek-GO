-- 初始 token 为空
local token = nil

-- 登录接口配置
local path = "/users/login"
local method = "POST"

-- 共有的 headers 设置
wrk.headers["Content-Type"] = "application/json"
wrk.headers["User-Agent"] = "wrk/8.7.1" -- 这里必须填真实的 UA，不能为空，否则后端可能会拒

-- 请求生成函数
request = function()
    if not token then
        -- 如果没有 token，发登录请求
        local body = '{"email": "123@qq.com","password": "21190854416@qq123"}'
        return wrk.format(method, path, wrk.headers, body)
    else
        -- 如果已经有 token，发 profile 请求（GET 不需要 body）
        return wrk.format(method, path, wrk.headers, nil)
    end
end

-- 响应处理函数
response = function(status, headers, body)
    -- 如果没有 token 且登录成功
    if not token and status == 200 then
        -- 尝试从响应头里拿 token (注意大小写)
        local jwt = headers["X-Jwt-Token"] or headers["x-jwt-token"]

        if jwt then
            token = jwt
            -- 修改请求路径为 profile
            path = "/users/profile"
            -- 修改请求方法为 GET
            method = "GET"
            -- 注意：这里是 "Bearer %s"，不是 "Bear :%s"，且不要漏掉空格
            wrk.headers["Authorization"] = string.format("Bearer %s", token)
        end
    end
end