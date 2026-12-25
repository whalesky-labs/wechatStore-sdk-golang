# 微信小店回调事件

| 事件 | Go 类型 | 说明 |
| --- | --- | --- |
| [ApiDiffEvent](https://developers.weixin.qq.com/doc/store/shop/notify/common_callback/API_change_log_callback.html) | [ApiDiffEvent](../callback/apidiffevent_gen.go) | API 变更日志回调 |
| [channels_ec_acct_notify](https://developers.weixin.qq.com/doc/store/shop/notify/funds_callback/channels_ec_acct_notify.html) | [AcctNotify](../callback/channels_ec_acct_notify_gen.go) | 结算账户变更回调 |
| [channels_ec_aftersale_update](https://developers.weixin.qq.com/doc/store/shop/notify/aftersale_callback/channels_ec_aftersale_update.html) | [AftersaleUpdate](../callback/channels_ec_aftersale_update_gen.go) | 售后单更新通知 |
| [channels_ec_brand](https://developers.weixin.qq.com/doc/store/shop/notify/brand_callback/brand_event.html) | [Brand](../callback/channels_ec_brand_gen.go) | 品牌资质事件通知 |
| [channels_ec_change_status](https://developers.weixin.qq.com/doc/store/shop/notify/storebasics_callback/channels_ec_basic_change_status.html) | [ChangeStatus](../callback/channels_ec_change_status_gen.go) | 小店状态变更回调事件 |
| [channels_ec_close_store](https://developers.weixin.qq.com/doc/store/shop/notify/storebasics_callback/channels_ec_basic_close_store.html) | [CloseStore](../callback/channels_ec_close_store_gen.go) | 小店最终注销回调事件 |
| [channels_ec_complaint_update](https://developers.weixin.qq.com/doc/store/shop/notify/aftersale_callback/channels_ec_complaint_update.html) | [ComplaintUpdate](../callback/channels_ec_complaint_update_gen.go) | 纠纷单更新通知 |
| [channels_ec_coupon_create](https://developers.weixin.qq.com/doc/store/shop/notify/coupon_callback/channels_ec_coupon_create.html) | [CouponCreate](../callback/channels_ec_coupon_create_gen.go) | 创建优惠券通知 |
| [channels_ec_coupon_delete](https://developers.weixin.qq.com/doc/store/shop/notify/coupon_callback/channels_ec_coupon_delete.html) | [CouponDelete](../callback/channels_ec_coupon_delete_gen.go) | 删除优惠券通知 |
| [channels_ec_coupon_expire](https://developers.weixin.qq.com/doc/store/shop/notify/coupon_callback/channels_ec_coupon_expire.html) | [CouponExpire](../callback/channels_ec_coupon_expire_gen.go) | 优惠券过期通知 |
| [channels_ec_coupon_info_change](https://developers.weixin.qq.com/doc/store/shop/notify/coupon_callback/channels_ec_coupon_info_change.html) | [CouponInfoChange](../callback/channels_ec_coupon_info_change_gen.go) | 优惠券信息更新通知 |
| [channels_ec_coupon_invalid](https://developers.weixin.qq.com/doc/store/shop/notify/coupon_callback/channels_ec_coupon_invalid.html) | [CouponInvalid](../callback/channels_ec_coupon_invalid_gen.go) | 作废优惠券通知 |
| [channels_ec_coupon_receive](https://developers.weixin.qq.com/doc/store/shop/notify/coupon_callback/channels_ec_coupon_receive.html) | [CouponReceive](../callback/channels_ec_coupon_receive_gen.go) | 领取优惠券通知 |
| [channels_ec_gen_order_info_init](https://developers.weixin.qq.com/doc/store/shop/notify/wxa_callback/channels_ec_gen_order_info_init.html) | [GenOrderInfoInit](../callback/channels_ec_gen_order_info_init_gen.go) | 用户进入下单页获取初始会员权益 |
| [channels_ec_guarantee_update](https://developers.weixin.qq.com/doc/store/shop/notify/aftersale_callback/channels_ec_guarantee_update.html) | [GuaranteeUpdate](../callback/channels_ec_guarantee_update_gen.go) | 保障单更新通知 |
| [channels_ec_order_cancel](https://developers.weixin.qq.com/doc/store/shop/notify/order_callback/channels_ec_order_cancel.html) | [OrderCancel](../callback/channels_ec_order_cancel_gen.go) | 订单取消 |
| [channels_ec_order_confirm](https://developers.weixin.qq.com/doc/store/shop/notify/order_callback/channels_ec_order_confirm.html) | [OrderConfirm](../callback/channels_ec_order_confirm_gen.go) | 订单确认收货 |
| [channels_ec_order_deliver](https://developers.weixin.qq.com/doc/store/shop/notify/order_callback/channels_ec_order_deliver.html) | [OrderDeliver](../callback/channels_ec_order_deliver_gen.go) | 订单发货 |
| [channels_ec_order_ext_info_update](https://developers.weixin.qq.com/doc/store/shop/notify/order_callback/channels_ec_order_ext_info.html) | [OrderExtInfoUpdate](../callback/channels_ec_order_ext_info_update_gen.go) | 订单其他信息更新 |
| [channels_ec_order_new](https://developers.weixin.qq.com/doc/store/shop/notify/order_callback/channels_ec_order_new.html) | [OrderNew](../callback/channels_ec_order_new_gen.go) | 订单下单 |
| [channels_ec_order_pay](https://developers.weixin.qq.com/doc/store/shop/notify/order_callback/channels_ec_order_pay.html) | [OrderPay](../callback/channels_ec_order_pay_gen.go) | 订单支付成功 |
| [channels_ec_order_settle](https://developers.weixin.qq.com/doc/store/shop/notify/order_callback/channels_ec_order_settle.html) | [OrderSettle](../callback/channels_ec_order_settle_gen.go) | 订单结算成功 |
| [channels_ec_order_unuse_vip_discount](https://developers.weixin.qq.com/doc/store/shop/notify/wxa_callback/channels_ec_order_unuse_vip_discount.html) | [OrderUnuseVIPDiscount](../callback/channels_ec_order_unuse_vip_discount_gen.go) | 用户取消使用会员权益 |
| [channels_ec_order_use_vip_discount](https://developers.weixin.qq.com/doc/store/shop/notify/wxa_callback/channels_ec_order_use_vip_discount.html) | [OrderUseVIPDiscount](../callback/channels_ec_order_use_vip_discount_gen.go) | 用户下单使用会员权益 |
| [channels_ec_order_wait_shipping](https://developers.weixin.qq.com/doc/store/shop/notify/order_callback/channels_ec_order_wait_shipping.html) | [OrderWaitShipping](../callback/channels_ec_order_wait_shipping_gen.go) | 订单待发货 |
| [channels_ec_user_coupon_expire](https://developers.weixin.qq.com/doc/store/shop/notify/coupon_callback/channels_ec_user_coupon_expire.html) | [UserCouponExpire](../callback/channels_ec_user_coupon_expire_gen.go) | 用户优惠券过期通知 |
| [channels_ec_user_coupon_unuse](https://developers.weixin.qq.com/doc/store/shop/notify/coupon_callback/channels_ec_user_coupon_unuse.html) | [UserCouponUnuse](../callback/channels_ec_user_coupon_unuse_gen.go) | 优惠券返还通知 |
| [channels_ec_user_coupon_use](https://developers.weixin.qq.com/doc/store/shop/notify/coupon_callback/channels_ec_user_coupon_use.html) | [UserCouponUse](../callback/channels_ec_user_coupon_use_gen.go) | 优惠券核销通知 |
| [channels_ec_vip_user_auto_add](https://developers.weixin.qq.com/doc/store/shop/notify/wxa_callback/channels_ec_vip_user_auto_add.html) | [VIPUserAutoAdd](../callback/channels_ec_vip_user_auto_add_gen.go) | 用户静默关联小店会员通知 |
| [channels_ec_vip_user_info_get](https://developers.weixin.qq.com/doc/store/shop/notify/wxa_callback/channels_ec_vip_user_info_get.html) | [VIPUserInfoGet](../callback/channels_ec_vip_user_info_get_gen.go) | 静默关联时获取小程序会员信息 |
| [channels_ec_withdraw_notify](https://developers.weixin.qq.com/doc/store/shop/notify/funds_callback/channels_ec_withdraw_notify.html) | [WithdrawNotify](../callback/channels_ec_withdraw_notify_gen.go) | 提现回调 |
| [commkf_send_msg_to_kf](https://developers.weixin.qq.com/doc/store/shop/notify/kf_callback/kf_msg_event.html) | [CommKFSendMsgToKF](../callback/commkf_send_msg_to_kf_gen.go) | 客服消息事件 |
| [ec_platform_kf_create_mch_ticket](https://developers.weixin.qq.com/doc/store/shop/notify/platformkf/ec_platform_kf_create_mch_ticket.html) | [ECPlatformKFCreateMchTicket](../callback/ec_platform_kf_create_mch_ticket_gen.go) | 工单创建通知 |
| [ec_platform_kf_ticket_timeout](https://developers.weixin.qq.com/doc/store/shop/notify/platformkf/ec_platform_kf_ticket_timeout.html) | [ECPlatformKFTicketTimeout](../callback/ec_platform_kf_ticket_timeout_gen.go) | 工单超时通知 |
| [ewaybill_push_path](https://developers.weixin.qq.com/doc/store/shop/notify/merchant_callback/ewaybill_push_path.html) | [EwaybillPushPath](../callback/ewaybill_push_path_gen.go) | 物流轨迹推送通知 |
| [product_category_audit](https://developers.weixin.qq.com/doc/store/shop/notify/category_callback/ProductCategoryAudit.html) | [ProductCategoryAudit](../callback/product_category_audit_gen.go) | 类目审核结果通知 |
| [product_spu_audit](https://developers.weixin.qq.com/doc/store/shop/notify/product_callback/ProductSpuAudit.html) | [ProductSPUAudit](../callback/product_spu_audit_gen.go) | 商品审核 |
| [product_spu_listing](https://developers.weixin.qq.com/doc/store/shop/notify/product_callback/ProductSpuListing.html) | [ProductSPUListing](../callback/product_spu_listing_gen.go) | 商品上下架 |
| [product_spu_timing_onsale](https://developers.weixin.qq.com/doc/store/shop/notify/product_callback/Product_TimingOnSale_Event_Notification.html) | [ProductSPUTimingOnsale](../callback/product_spu_timing_onsale_gen.go) | 商品定时开售 |
| [product_spu_update](https://developers.weixin.qq.com/doc/store/shop/notify/product_callback/ProductSpuUpdate.html) | [ProductSPUUpdate](../callback/product_spu_update_gen.go) | 商品更新 |
| [qrcode_status](https://developers.weixin.qq.com/doc/store/shop/notify/funds_callback/qrcode_status.html) | [QRCodeStatus](../callback/qrcode_status_gen.go) | 提现二维码回调 |
| [set_shop_headimg](https://developers.weixin.qq.com/doc/store/shop/notify/storebasics_callback/set_headimg.html) | [SetShopHeadimg](../callback/set_shop_headimg_gen.go) | 小店修改头像事件 |
| [set_shop_nickname](https://developers.weixin.qq.com/doc/store/shop/notify/storebasics_callback/set_shop_nickname.html) | [SetShopNickname](../callback/set_shop_nickname_gen.go) | 小店修改名称回调事件 |
