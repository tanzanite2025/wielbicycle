# 商品图片与 SKU 主图关联规则

本文定义所有商品类型共用的商品媒体归属规则，适用于车圈、轮组、花鼓、外胎、辐条、辐条帽、碳纤维辐条、辐条修补件和通用商品。

## 统一录入顺序

商品编辑器统一按“商品资料 → 商品类型规格或适配信息 → SKU 与库存 → 清关资料 → 发布设置”组织。没有独立规格步骤的商品类型会跳过该步骤。商品图片与 SKU 图片放在“商品资料”中，紧跟详细描述之后。

## 图片归属

| 媒体范围 | 关联方式 | 主图作用 | 展示范围 |
| --- | --- | --- | --- |
| 商品公共媒体 | `variant_id` 为空 | 商品主图是该商品的主图 | 商品列表、精选展示、快速购买商品卡片和商品详情中的公共图集 |
| SKU 媒体 | 关联一个已保存 SKU 的 `variant_id` | SKU 主图只在该 SKU 媒体范围内生效 | 对应 SKU 被选中时的商品详情图集 |

商品主图和 SKU 主图是两条独立设置。每个商品公共媒体范围最多一张商品主图，每个 SKU 媒体范围最多一张 SKU 主图。设置、删除或替换 SKU 主图不会改动商品主图，也不会让 SKU 图片成为商品列表或精选卡片的封面。

商品表单在“商品资料”步骤的描述编辑器之后紧接媒体区。新上传或从媒体库添加的图片默认属于商品公共媒体。保存 SKU 后，可以把媒体关联到该 SKU，并在 SKU 自己的媒体范围内设置 SKU 主图。

`is_primary` 是唯一的主图状态字段，`media_type` 表示图片或视频。媒体模型、管理接口和前台接口都不保存或返回派生的 `role`。媒体编辑界面通过“设为主图”操作修改主图状态。每个媒体范围没有明确主图时，保存流程会将该范围内第一张可见图片设为主图。

商品媒体只归属于商品或 SKU，SKU 归属由 `variant_id` 表示。媒体模型、管理接口和数据库不提供选项值媒体关联。车圈涂装和水标选项图通过各自目录的图片 URL 展示，不参与商品主图或 SKU 图集。

## 前台展示

商品列表、精选展示、快速购买商品卡片和其他商品级缩略图只读取商品公共媒体。它们优先使用商品主图，缺少商品主图时才回退到商品公共图片中的其他图片。SKU 媒体不会参与商品级封面选择。购物车行项目可优先显示该行所选 SKU 的图片，没有时回退到商品公共图片。

商品详情页根据当前商品类型读取选中的 SKU 图片和公共图片。车圈图集显示当前 SKU 图片并合并商品公共图片。其他商品类型有当前 SKU 媒体时显示该 SKU 媒体，没有时回退到商品公共媒体和商品缩略图。商品列表中的图片、选项缩略图和其他 SKU 的媒体都不会被拿来填充当前 SKU 图集。

车圈涂装和水标目录中的选项缩略图只展示在购买选项上。它们不属于商品主图，也不属于 SKU 图集图片。

## 代码位置

- 后台图片范围、主图标签和编辑操作：[ProductMediaSection.vue](src/components/admin/product/ProductMediaSection.vue)
- 各商品类型共用的主图范围归一化和表单数据处理：[productMediaForm.ts](src/lib/productMediaForm.ts)
- 所有商品类型共用的步骤顺序和错误字段定义：[productEditorWorkflowStepDefinitions.ts](src/modules/product/productEditorWorkflowStepDefinitions.ts)
- 后端商品媒体归属与主图范围校验：[product_admin_media_builder.go](../../internal/service/product_admin_media_builder.go)
- 商品级缩略图只读取商品公共媒体：[productMediaPresentation.ts](src/lib/productMediaPresentation.ts)
- 快速购买预览只读取商品公共媒体：[QuickBuyFlows.vue](src/views/QuickBuyFlows.vue)
- 商品详情图集按 SKU 读取媒体：[useProductDetailMedia.ts](../../../nuxt-i18n/app/composables/useProductDetailMedia.ts)
