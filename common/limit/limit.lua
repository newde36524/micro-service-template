if redis.call("exists",KEYS[1]) == 1 then
    if tonumber(redis.call("DECR",KEYS[1])) > tonumber(0) then
        return "OK"
    else
        return "NO"
    end
else
return redis.call("SET",KEYS[1],ARGV[1],"PX",ARGV[2])
end