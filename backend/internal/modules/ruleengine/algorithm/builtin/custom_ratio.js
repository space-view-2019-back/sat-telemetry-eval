// === 自定义比值算法 ===
// 读取两个参数值，计算比值，判断是否达到阈值

function validate(params) {
    if (!params.K01) return "缺少 K01 参数";
    if (!params.K02) return "缺少 K02 参数";
    if (params.V01 === undefined || params.V01 === null) return "缺少 V01 参数";
    return null;
}

function evaluate(params, facts) {
    var key1 = params.K01;
    var key2 = params.K02;
    var threshold = Number(params.V01);

    var val1 = getInputValue(facts, key1);
    var val2 = getInputValue(facts, key2);

    if (val1 === null || val2 === null) {
        return { matched: false, code: "INPUT_NOT_FOUND", message: "\u53c2\u6570\u4e0d\u5b58\u5728" };
    }
    if (val2 === 0) {
        return { matched: false, code: "DIVISION_BY_ZERO", message: "\u9664\u96f6\u9519\u8bef" };
    }

    var ratio = val1 / val2;

    if (ratio >= threshold) {
        return { matched: true, code: "CUSTOM_RATIO_TRIGGERED", message: "\u6bd4\u503c=" + ratio.toFixed(4) + "\u2265" + threshold };
    }
    return { matched: false, code: "CUSTOM_RATIO_NORMAL", message: "\u6bd4\u503c=" + ratio.toFixed(4) + "<" + threshold };
}

// Helper: 从 facts 中提取数值
function getInputValue(facts, key) {
    if (!facts || !facts.inputs) return null;
    var input = facts.inputs[key];
    if (input === undefined || input === null) return null;
    if (typeof input === "number") return input;
    if (typeof input === "object" && input.value !== undefined) return Number(input.value);
    return Number(input);
}
