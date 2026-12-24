// 视觉体系：提取自原软件 tokens.css（118 项设计令牌）。
// 宣纸米白 #F5F2EB · 墨绿 #1F4433 · 朱砂 #A94442 · 泥金 #E6C96A，
// 与 OPIC 技术底座玻璃外壳融合，保留深/亮双主题。
import { theme as antdTheme, type ThemeConfig } from 'antd'

// 墨绿夜色（暗色主题）
export const glassDarkTheme: ThemeConfig = {
  hashed: false,
  algorithm: antdTheme.darkAlgorithm,
  token: {
    colorPrimary: '#3E8A6A',
    colorInfo: '#3E8A6A',
    colorSuccess: '#2E7D32',
    colorWarning: '#C48A20',
    colorError: '#C45855',
    borderRadius: 8,
    fontSize: 14,
    colorBgLayout: '#101A15',
    colorBgContainer: 'rgba(24, 38, 31, 0.72)',
    colorBgElevated: 'rgba(30, 46, 37, 0.92)',
    colorBorder: 'rgba(212, 205, 188, 0.22)',
    colorBorderSecondary: 'rgba(212, 205, 188, 0.12)',
    colorText: 'rgba(245, 242, 235, 0.9)',
    colorTextSecondary: 'rgba(212, 210, 200, 0.8)',
    colorTextTertiary: 'rgba(212, 210, 200, 0.58)',
    colorTextQuaternary: 'rgba(212, 210, 200, 0.4)',
    boxShadowSecondary: '0 10px 34px rgba(0, 0, 0, 0.45)',
  },
  components: {
    Card: {
      borderRadiusLG: 12,
      paddingLG: 20,
      colorBgContainer: 'rgba(24, 38, 31, 0.72)',
      colorBorderSecondary: 'rgba(212, 205, 188, 0.12)',
    },
    Layout: {
      headerBg: 'transparent',
      bodyBg: '#101A15',
      siderBg: 'transparent',
    },
    Menu: {
      darkItemBg: 'transparent',
      darkSubMenuItemBg: 'transparent',
      darkItemSelectedBg: 'rgba(62, 138, 106, 0.85)',
      darkItemHoverBg: 'rgba(255, 255, 255, 0.07)',
      itemBorderRadius: 8,
      itemMarginInline: 8,
    },
    Table: {
      headerBg: 'rgba(230, 201, 106, 0.05)',
      headerColor: 'rgba(245, 242, 235, 0.82)',
      rowHoverBg: 'rgba(62, 138, 106, 0.1)',
      borderColor: 'rgba(212, 205, 188, 0.1)',
      colorBgContainer: 'transparent',
    },
    Modal: {
      contentBg: 'rgba(26, 40, 33, 0.9)',
      headerBg: 'transparent',
    },
    Button: {
      controlHeight: 34,
      primaryShadow: '0 4px 14px rgba(31, 68, 51, 0.4)',
    },
    Tooltip: {
      colorBgSpotlight: 'rgba(26, 40, 33, 0.94)',
    },
  },
}

// 宣纸米白（亮色，默认，与原软件一致）
export const glassLightTheme: ThemeConfig = {
  hashed: false,
  algorithm: antdTheme.defaultAlgorithm,
  token: {
    colorPrimary: '#1F4433',
    colorInfo: '#1F4433',
    colorSuccess: '#2E7D32',
    colorWarning: '#9A5B00',
    colorError: '#A94442',
    borderRadius: 8,
    fontSize: 14,
    colorBgLayout: '#F5F2EB',
    colorBgContainer: 'rgba(255, 255, 255, 0.86)',
    colorBgElevated: '#FFFFFF',
    colorBorder: '#E8E4D9',
    colorBorderSecondary: '#EFEDE7',
    colorText: '#363636',
    colorTextSecondary: '#6B6B6B',
    colorTextTertiary: '#6A6A6A',
    colorTextQuaternary: '#9A9A9A',
    boxShadowSecondary: '0 4px 16px rgba(31, 68, 51, 0.08)',
  },
  components: {
    Card: {
      borderRadiusLG: 12,
      paddingLG: 20,
      colorBgContainer: 'rgba(255, 255, 255, 0.88)',
      colorBorderSecondary: '#E8E4D9',
    },
    Layout: {
      headerBg: 'transparent',
      bodyBg: '#F5F2EB',
      siderBg: 'transparent',
    },
    Menu: {
      itemBg: 'transparent',
      subMenuItemBg: 'transparent',
      itemSelectedBg: '#EAF0EA',
      itemSelectedColor: '#1F4433',
      itemHoverBg: '#F5F0EA',
      itemBorderRadius: 8,
      itemMarginInline: 8,
    },
    Table: {
      headerBg: '#F0EDE7',
      headerColor: '#363636',
      rowHoverBg: '#F5F8F4',
      borderColor: '#E8E4D9',
      colorBgContainer: 'transparent',
    },
    Button: {
      controlHeight: 34,
      primaryShadow: '0 4px 14px rgba(31, 68, 51, 0.22)',
    },
  },
}
