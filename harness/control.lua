-- Written by factorio-headless for every test. It runs one test file of the project being tested.
--
-- The test file returns a function, which runs once the scenario has had a few ticks to set up. The test passes
-- unless it raises an error. A test that needs time returns a function from it instead, which runs every tick
-- until it returns true.

local name = "__TEST_NAME__"
local test = require("__TEST_MODULE__")

local function finish(ok, message)
	if ok then
		log("FACTORIO-HEADLESS PASS " .. name)
	else
		log("FACTORIO-HEADLESS FAIL " .. name .. ": " .. tostring(message))
	end
	script.finish_test(ok)
end

script.on_nth_tick(__START_TICK__, function()
	script.on_nth_tick(__START_TICK__, nil)

	local ok, result = pcall(test)
	if not ok or type(result) ~= "function" then
		finish(ok, result)
		return
	end

	script.on_nth_tick(1, function()
		local step_ok, done = pcall(result)
		if not step_ok or done == true then
			script.on_nth_tick(1, nil)
			finish(step_ok, done)
		end
	end)
end)
