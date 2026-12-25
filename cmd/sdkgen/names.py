"""Go spellings for the catalog's concatenated English identifiers."""

SERVICES = {
    'ApimgntCommon': 'Common', 'ApimgntResource': 'Resource',
    'ChannelsShopAftersaleAftersale': 'AfterSale', 'ChannelsShopAftersaleComplaint': 'Complaint',
    'ChannelsShopAftersaleGuarantee': 'Guarantee', 'ChannelsShopCategory': 'Category',
    'ChannelsShopDeliveryAddress': 'Address', 'ChannelsShopDeliveryDelivery': 'Delivery',
    'ChannelsShopDeliveryEwaybill': 'EWaybill', 'ChannelsShopDeliveryMerchant': 'Freight',
    'ChannelsShopOrder': 'Order', 'ChannelsShopProductGift': 'GiftProduct',
    'ChannelsShopProductGiftactivity': 'GiftActivity',
    'ChannelsShopProductLimiteddiscounttask': 'LimitedDiscountTask',
    'ChannelsShopProductShop': 'Product', 'ChannelsShopProductStock': 'Stock',
    'FavoriteShopfavorite': 'Favorite', 'FundsFunds': 'Funds',
    'FundsQrcode': 'FundsQRCode', 'HomepageShoptype': 'HomepageShopType',
    'HomepageStorewindow': 'HomepageStoreWindow', 'Kf': 'KF',
    'MiniandstoreBasic': 'MiniAndStoreBasic', 'MiniandstoreCooperationGift': 'CooperationGift',
    'Platformkf': 'PlatformKF', 'Qic': 'QIC', 'Storemanage': 'Store', 'Vip': 'VIP',
    'Wecom': 'WeCom', 'WxamemberShop': 'WXAMemberShop', 'WxamemberWxa': 'WXAMemberWXA',
}

# Match the original API name case-insensitively, ignoring underscores.
METHODS = {name.lower(): name for name in """
ClearAPIQuota GetAPIDomainIP GetAPIQuota GetCallbackIP GetRIDInfo
GetDataByMediaID ImgUploadV2 QualificationUpload VideoFinishUpload VideoGetPlayInfo VideoInitUpload VideoUploadPart
AddBrandLogic CancelAuditBrandLogic DeleteBrandLogic GetAllBrandsLogic GetBrandListLogic GetBrandLogic GetValidBrandListLogic UpdateBrandLogic
GetCategoryProductRule AcceptApply AcceptExchangeReship ApplyVirtualTelNum GenAfterSaleOrder GetAfterSaleList GetAfterSaleOrder
GetAfterSaleReason GetAfterSaleRejectReason HandleFastExchangeReceipt MerchantReship MerchantUpdateAfterSale MerchantUpdateReshipExpress
MMECAPIGetAfterSaleReasonByOrder MMECAPIGetExchangeableSKUList RefundPriceDiff RejectApply RejectExchangeReship UploadRefundCertificate
AddComplaintMaterial AddComplaintProof GetComplaintOrder MMECAPISyncWorkOrder GetGuaranteeOrder MerchantAcceptGuarantee
MerchantModifyGuarantee MerchantProofGuarantee MerchantRefuseGuarantee SearchGuaranteeOrder AddCategory CancelAuditCategory GetAllCategory
GetBizCatFlowDetail GetBizCatFlowList GetCategoryDetail GetCategoryRelationDetail GetCategoryRelationList AddAddress DeleteAddress
GetAddress GetAddressList UpdateAddress GetDeliveryCompanyListNew SendDelivery EWaybillAddSubOrder EWaybillBatchPrintOrder
EWaybillCancelOrder EWaybillCreateOrder EWaybillCreateTemplate EWaybillDelTemplate EWaybillGetTemplateConfig EWaybillGetAcct
EWaybillGetDeliveryList EWaybillGetOrder EWaybillGetTemplate EWaybillGetTemplateByID EWaybillPreCreateOrder EWaybillPrintOrder
EWaybillUpdateCollectionInfo EWaybillUpdateTemplate GetServiceResult AddFreightTemplate GetFreightTemplateDetail GetFreightTemplateList UpdateFreightTemplate
AcceptOrderAddressModifyApply ApplyRealNumber ApplyVirtualNumberAgain ApprovePreShipmentChangeSKU ChangeDeliveryInfo ChangeMerchantNotes
ChangeOrderAddress ChangeOrderPrice DecodeSensitiveInfo DelayVirtualNumber GetOrder GetOrderList GetPresentSubOrder
GetPreShipmentChangeSKUWaitHandleList GetRealNumberViewAudit PresentNote PrivateNumberAddPhone PrivateNumberSendVerifyCode
PullShopUserBookingList QueryDeliveryNegotiation RejectOrderAddressModifyApply RejectPreShipmentChangeSKU SearchOrder SetBlindBoxItem SubmitDeliveryNegotiation SubmitFreshInspectInfo
AddGiftProduct GetGiftProduct GetGiftProductList SetProductAsGift UpdateGiftProduct UpdateGiftStock AddGiftActivity StopGiftActivity
AddLimitedDiscountTask DeleteLimitedDiscountTask GetLimitedDiscountTaskList StopLimitedDiscountTask UpdateLimitedDiscountTask
AddProduct AddProductThirdPartySource BeginTimingSale CancelAuditProduct CancelTimingSale CategoryPrecheck DeleteProduct DelistingProduct
ExternalProductMapping ExternalProductMappingNew GetProduct GetProductAuditQuota GetProductAuditStrategy GetProductH5URL GetProductList
GetProductQRCode GetProductRestrictedInfo GetProductScheme GetProductTagLink ListingProduct ProductBrandRecommend SetProductAuditStrategy
UpdateProduct UpdateProductAuditFree BatchGetStock BatchGetStockV2 GetStock GetStockFlow UpdateStock
GetShopFinderAuthorizationList GetShopFinderList GetShopFinderOverall GetShopFinderProductList GetShopFinderProductOverall GetShopLiveList
GetShopOverall GetShopProductData GetShopProductList GetShopSaleProfileData CreateCoupon GetCoupon GetCouponList GetUserCoupon GetUserCouponList UpdateCoupon UpdateCouponStatus
ECGetBankByNum ECGetBankList ECGetCity ECGetProvince ECGetSubBranch GetBalance GetBankAcct GetFundsFlowDetail GetFundsFlowList
GetWithdrawDetail GetWithdrawList ListOrderFlow SetBankAcct SubmitWithdraw ECCheckQRCode ECGetQRCode
CancelBackgroundApply GetBackground RemoveBackground SubmitBackgroundApply CancelBannerApply GetBanner RemoveBanner SubmitBannerApply
GetClassificationTree GetStoreWindowProductList HideStoreWindowProduct ReorderStoreWindowProduct SetTopStoreWindowProduct COSUpload SendMsg
BatchAddHeadSupplierItem BatchAddItem GetItem GetItemList ListSPUPromotionPlans ListSPUPromotionTalents UpdItem
GetPromoter GetPromoterList GetTalentProductData UpdateTalent GetDownloadURL UploadEC SetPresentWishMessage
GetInspectConfig GetInspectSubmitConfig PrintInspectCode RegisterLogistics SubmitInspectInfo GetShopH5URL GetShopQRCode GetShopTagLink MMECAPIBasicInfo
SupplyOrderGet SupplyOrderList SupplyOrderSearch GetUserInfo GetUserList GetUserScoreFlowRecord GetVIPUserScore
AddCoverLocations CreateWarehouse DelCoverLocations GetAddressCode GetAddressPrioritySort GetWarehouse GetWarehouseList GetWarehouseStock
SetAddressPrioritySort UpdateWarehouseDetail UpdateWarehouseStock ShopGetWeComOpenID V3GetWXAInfo V3WXAAddUserInfo V3WXADelUserInfo V3WXAGetShopList V3WXAGetUserInfo V3WXAGetUserList V3WXAUpdateUserInfo
""".split()}

WORDS = {w.lower(): w for w in """
ID URL API IP SKU SPU QR VIP WXA H5 HTML JSON XML MD5 SHA SKU SN KF EC DNS CDATA COS UUID HTTP HTTPS CDN GPS
AppID OpenID UnionID UserID ErrCode ErrMsg QRCode WeCom PartNum RID AppSecret Timestamp IDs URLs AppIDs OpenIDs CommKF CategoryID
""".split()}


def pascal(name):
    return ''.join(WORDS.get(w.lower(), w[0].upper() + w[1:]) for w in name.split('_') if w)
