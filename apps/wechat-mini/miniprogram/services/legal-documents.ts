export type LegalDocumentType = 'terms' | 'privacy'

interface LegalDocument {
  title: string
  sections: { title: string; paragraphs: string[]; important?: boolean }[]
}

const company = '懂修匠（湖北）科技服务有限公司'
const serviceContact = '15897706069'

export const legalDocuments: Record<LegalDocumentType, LegalDocument> = {
  terms: {
    title: '用户协议',
    sections: [
      {
        title: '服务与下单',
        paragraphs: [
          company + '通过本小程序在汉川市提供全屋保洁，负责订单、收款、开票和售后。你可以直接浏览服务，预约和查看个人订单时需登录。',
          '下单前请核对服务范围、数量、价格、联系人、地址和期望上门时间。服务内容和计价以订单约定为准，师傅会与你联系确认上门时间。请通过订单页面使用微信支付。',
        ],
      },
      {
        title: '收费、取消和退款',
        important: true,
        paragraphs: [
          '上门不另收费。师傅按原订单提供服务，超出原订单的项目不在现场提供或收费。',
          '已付款且服务尚未开始时可取消，实付款全额原路退回。师傅已出发、已到场或暂时联系不上你时，也不收空跑费或取消费。',
          '因我们原因导致订单全部无法履行并解除的，退还本单实收款。服务已开始但只完成部分，双方确认取消剩余服务后，按订单明细结算已完成且符合约定的部分，其余实付款原路退回。',
        ],
      },
      {
        title: '验收与售后',
        important: true,
        paragraphs: [
          '师傅提交完工记录后，你可以确认验收或反馈问题。提交满 7 天仍待验收的工单可能由系统自动验收。验收状态不影响你依法反映质量问题、提出售后或要求退款的权利。',
          '各服务的额外质保按下单前展示并在订单中确认的承诺执行。申请改约、取消、退款、发票或售后，可在相应订单中操作或联系公司客服 ' + serviceContact + '。',
        ],
      },
    ],
  },
  privacy: {
    title: '隐私协议',
    sections: [
      {
        title: '个人信息处理者',
        paragraphs: [
          company + '负责处理本小程序的个人信息。公司客服 ' + serviceContact + ' 受理个人信息请求。你可以直接浏览公开服务。',
        ],
      },
      {
        title: '我们处理哪些信息',
        paragraphs: [
          '登录时，经微信授权获取你的手机号和小程序账户标识，用于创建或匹配账户。你可自行设置头像和昵称。',
          '预约及履约时处理联系人、手机号、服务地址、门牌、预约时间、服务和订单记录。你可以手动填写地址，也可以授权微信地图帮你选址。我们保存你提交的地址文字。',
          '你可以选填需求备注或上传照片、视频。师傅可能拍摄与服务直接相关的现场影像，用于履约、验收和售后。请避免上传他人证件、人脸或其他无关信息。',
          '支付和退款时处理订单号、金额、渠道交易号及支付或退款状态，用于核对收付款及对账。为保障账户和订单安全，记录必要的请求时间、来源和操作结果。',
        ],
      },
      {
        title: '谁可以使用这些信息',
        paragraphs: [
          '负责本单的师傅和客服可按工作需要查看上门联系、地址、服务需求及相关凭证。微信提供登录、地图、收款和退款能力，腾讯云 CloudBase 用于支付处理，阿里云 OSS 用于私有媒体存储。相关生产服务部署在中国内地。',
        ],
      },
      {
        title: '保存期限',
        paragraphs: [
          '账户、订单和支付资料保存至完成相关处理及满足法定保存要求所需的期限。订单影像通常保留至订单结束后 90 天，上传满 7 天仍无业务引用的影像到期清理。售后、争议尚未结束或依法须保存时，仅保留必要资料，达到删除条件后清理。',
        ],
      },
      {
        title: '你的选择和权利',
        paragraphs: [
          '你可以在「我的」管理头像、昵称和常用地址，在微信或系统设置中管理定位等授权。你也可以联系公司客服 ' + serviceContact + '，申请查阅、复制、更正、删除个人信息、撤回同意或注销账户。',
        ],
      },
    ],
  },
}

export function openLegalDocument(document: LegalDocumentType) {
  wx.navigateTo({ url: '/pages/legal/index?document=' + document })
}
