import { expect, test } from "vitest";
import { readJsonLog } from "./jsonLog";
import { logLevel } from "./logFilter";

test("splits a line into level, message and the other fields", () => {
  const entry = readJsonLog('{"level":30,"time":1700000000,"msg":"order paid","order":5,"user":{"id":7},"tags":["a"],"error":null}');
  expect(entry.level).toBe("info");
  expect(entry.message).toBe("order paid");
  expect(entry.fields).toEqual([["order", "5"], ["user.id", "7"], ["tags", '["a"]'], ["error", "null"]]);
});

test("knows the fields of other loggers", () => {
  expect(readJsonLog('{"severity":"WARNING","message":"slow"}').level).toBe("warn");
  expect(readJsonLog('{"log":{"level":"fatal"},"message":"x"}')).toMatchObject({ level: "error", fields: [] });
  expect(readJsonLog('{"level":"custom","msg":"x"}')).toMatchObject({ level: "", fields: [["level", "custom"]] });
});

test("leaves other lines alone", () => {
  for (const line of ["hello", "{}", "{not json}", '["a"]', '{"a":1} tail', "", null]) expect(readJsonLog(line)).toBeNull();
});

test("the level of a JSON line comes from its level field", () => {
  expect(logLevel('{"level":"info","error":null,"msg":"ok"}')).toBe("info");
  expect(logLevel('{"level":50,"msg":"ok"}')).toBe("error");
  expect(logLevel('{"msg":"request failed"}')).toBe("error");
});
