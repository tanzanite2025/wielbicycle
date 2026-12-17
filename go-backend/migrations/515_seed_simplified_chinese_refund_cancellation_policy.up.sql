INSERT INTO settings (key, value, type, locale, "group", is_public, description, created_at, updated_at)
VALUES (
    'refund_cancellation_policy',
    $json$
    {
      "title": "退款与取消政策",
      "intro": "以下说明订单取消、退款、退货和换货的处理方式，帮助您清楚了解流程与条件。",
      "sections": [
        {
          "id": "eligibility",
          "title": "退货条件",
          "body": "对于有库存且非定制的商品，自送达之日起 30 天内，如商品未使用且保留原包装，我们接受退货申请。按订单生产或按要求定制的商品，适用“特殊订单”中的取消规则。"
        },
        {
          "id": "condition",
          "title": "商品状态",
          "body": "退回商品必须未使用、未损坏，并包含全部配件和说明书。未符合上述条件的退货申请，我们有权拒绝。"
        },
        {
          "id": "special-orders",
          "title": "特殊订单",
          "body": "非库存商品或按要求定制的商品（特殊订单）均按订单生产。生产或材料切割开始前可申请取消；生产开始后可能无法取消。如获准在生产开始后取消，我们可能会扣除 15%–20% 的定制处理费，用于已投入的材料和人工成本。"
        },
        {
          "id": "high-value-signature",
          "title": "高价值订单签收",
          "body": "总额达到 750 美元（USD）或以上的订单，送达时须由收件人本人签收。此签收要求属于我们的配送和争议防范流程。"
        },
        {
          "id": "process",
          "title": "办理流程",
          "bullets": [
            "请联系客户支持，并提供订单号和问题详情。",
            "我们会提供退货说明，并在适用时提供退货授权。",
            "请使用可追踪的方式寄回商品，并保留寄件凭证。"
          ]
        },
        {
          "id": "refund-timing",
          "title": "退款方式与时间",
          "body": "收到并检查退回商品后，我们会在 5–10 个工作日内按原支付方式办理退款。"
        },
        {
          "id": "shipping-costs",
          "title": "运费",
          "body": "除商品存在缺陷或发错商品外，退货运费由客户承担。除法律另有规定外，原始运费不予退还。"
        },
        {
          "id": "restocking-fee",
          "title": "重新入库与翻新费用",
          "body": "经审核，如符合条件的退货需要翻新，或缺少原包装或配件，我们可能会扣除不超过原购买金额 20% 的费用，最低扣费为 100 美元（USD）。"
        },
        {
          "id": "other-costs",
          "title": "其他费用",
          "body": "除保修政策另有规定外，运费、关税、税费及其他额外费用均由客户承担。"
        },
        {
          "id": "exchanges",
          "title": "换货",
          "body": "如需换货，请先发起退货申请。退货获批后再下新订单，以便确认库存并加快处理。"
        }
      ],
      "contact_label": "如对退款、取消或退货有疑问，请通过联系页面联系我们的客户支持团队。",
      "contact_url": "/company/contact",
      "updated_at": "2026-09-04T00:00:00Z"
    }
    $json$,
    'json',
    'zh_cn',
    'refund_cancellation',
    true,
    'Editable refund and cancellation policy content',
    NOW(),
    NOW()
)
ON CONFLICT (key, locale) DO NOTHING;
