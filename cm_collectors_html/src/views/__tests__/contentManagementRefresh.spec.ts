import { flushPromises, mount } from '@vue/test-utils';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import ElementPlus, { ElPagination, ElPopover, ElMessage } from 'element-plus';
import { eventBus } from '@/main';
import ContentView from '../ContentView.vue';
import ContentList from '@/components/content/contentList.vue';
import ContentListAdmin from '@/components/content/contentListAdmin.vue';
import CoverAdjuster from '@/components/setting/fileDatabaseSetting/coverAdjuster.vue';
import { appStoreData } from '@/storeData/app.storeData';

const mocks = vi.hoisted(() => ({ on: vi.fn(), list: vi.fn(), stats: vi.fn(), setDisplay: vi.fn(), summaries: vi.fn(), categoryRefresh:vi.fn() }));
vi.mock('@/components/content/CategoryBrowse.vue',()=>({default:{
  name:'CategoryBrowse',
  props:{externalFooter:Boolean},
  template:'<div class="category-view" />',
  data:()=>({pagination:{page:1,pageSize:2,total:8,visible:true,summary:'共 4 个分类 · 8 个展示组 · 16 个资源'}}),
  methods:{refresh:mocks.categoryRefresh,showDataList:()=>[],setPage(this:{pagination:{page:number}},value:number){this.pagination.page=value;}},
}}));
vi.mock('@/main', () => ({ eventBus: { on: mocks.on, off: vi.fn() } }));
vi.mock('@/assets/debounce', () => ({ debounce: (fn: (...args: unknown[]) => unknown) => fn }));
vi.mock('@/server/resourceGroup.server', () => ({ resourceGroupServer: { setDisplay: mocks.setDisplay, summaries: mocks.summaries } }));
vi.mock('@/server/resource.server', () => ({ resourceServer: { dataList: mocks.list, fileSizeStats: mocks.stats } }));
vi.mock('@/storeData/app.storeData', async () => {
  const { reactive } = await import('vue');
  const store = reactive({ currentFilesBases: { id: 'library' }, currentConfigApp: { pageLimit: 2 }, appConfig: {}, displayAdminFn: true, adminResourceStatus: true });
  return { appStoreData: () => store };
});
vi.mock('@/storeData/search.storeData', () => ({ searchStoreData: () => ({ searchData: {} }) }));
vi.mock('@/components/content/contentList.vue', () => ({ default: { props: ['dataList','groupPage'], template: '<div />', methods: { change: vi.fn() } } }));
vi.mock('@/components/content/contentListAdmin.vue', () => ({ default: { template: '<div />', emits: ['updateData'], methods: { change: vi.fn() } } }));
vi.mock('@/components/play/LibraryMomentsButton.vue', () => ({ default: { template: '<div />' } }));
vi.mock('@/components/setting/fileDatabaseSetting/coverAdjuster.vue', () => ({ default: { props:['disabled'],emits:['saving'],template: '<div />' } }));
vi.mock('@/components/playList/playListBtn.vue', () => ({ default: { template: '<div />' } }));

const response = (ids: string[], total: number) => ({ status: true, data: { dataList: ids.map(id => ({ id })), total } });
const mountView = () => mount(ContentView, { global: { plugins: [ElementPlus], directives: { admin: {} }, stubs: { InfoFilled: true } } });
beforeEach(() => {
  vi.clearAllMocks();
  appStoreData().adminResourceStatus = true;
  appStoreData().currentFilesBases.id = 'library';
  appStoreData().currentConfigApp.mergeResourceGroups = true;
  appStoreData().currentConfigApp.showVideoDuration = false;
  appStoreData().currentConfigApp.categoryBrowseEnabled=false;
  mocks.summaries.mockResolvedValue({status:true,data:{dataList:[],total:0}});
  mocks.setDisplay.mockResolvedValue({ status: true, data: true });
  mocks.list.mockResolvedValue(response(['a', 'b'], 3));
  mocks.stats.mockResolvedValue({ status: true, data: { totalSize: 1, totalFiles: 1, countedFiles: 1, uncountedFiles: 0 } });
});

it('普通用户即使保留了管理状态也不能进入管理面板', async () => {
  Object.assign(appStoreData(), { displayAdminFn: false });
  const wrapper = mountView();
  try {
    await flushPromises();
    expect(wrapper.findComponent(ContentListAdmin).exists()).toBe(false);
    expect(wrapper.findComponent(ContentList).exists()).toBe(true);
  } finally {
    wrapper.unmount();
    Object.assign(appStoreData(), { displayAdminFn: true });
  }
});

it('进出管理模式后弃用旧的组名摘要，即使本页成员没有变化', async () => {
  appStoreData().adminResourceStatus = false;
  mocks.list.mockResolvedValue({status:true,data:{dataList:[{id:'a',associationGroupId:'g'}],total:1}});
  mocks.summaries.mockResolvedValue({status:true,data:{dataList:[{id:'g',name:'旧名'}],total:1}});
  const wrapper = mountView();
  try {
    await flushPromises();
    expect(wrapper.getComponent(ContentList).props('groupPage')?.summaries[0].name).toBe('旧名');
    appStoreData().adminResourceStatus = true;
    await flushPromises();
    appStoreData().adminResourceStatus = false;
    await flushPromises();
    expect(wrapper.getComponent(ContentList).props('groupPage')).toBeUndefined();
  } finally { wrapper.unmount(); }
});

it('只为当前库刷新改名后的列表，并在卸载时解除监听', async () => {
  const wrapper = mountView();
  await flushPromises();
  const handler = mocks.on.mock.calls.find(call=>call[0]==='resource-group-renamed')![1] as (library:string)=>void;
  const calls=mocks.list.mock.calls.length;
  handler('other');
  await flushPromises();
  expect(mocks.list).toHaveBeenCalledTimes(calls);
  handler('library');
  await flushPromises();
  expect(mocks.list).toHaveBeenCalledTimes(calls+1);
  wrapper.unmount();
  expect(eventBus.off).toHaveBeenCalledWith('resource-group-renamed',handler);
});

it('分类浏览初次挂载不重复刷新，外部刷新等待数据完成后再回调',async()=>{
  appStoreData().adminResourceStatus=false;appStoreData().currentConfigApp.categoryBrowseEnabled=true;
  let resolve!:()=>void;mocks.categoryRefresh.mockReturnValueOnce(new Promise<void>(done=>{resolve=done;}));
  const w=mountView();
  try{await flushPromises();expect(w.find('.category-view').exists()).toBe(true);expect(mocks.list).not.toHaveBeenCalled();expect(mocks.categoryRefresh).not.toHaveBeenCalled();
    const callback=vi.fn();const completion=w.vm.init_DataList(callback);await flushPromises();expect(callback).not.toHaveBeenCalled();resolve();await completion;expect(callback).toHaveBeenCalledOnce();
  }finally{w.unmount()}
});
afterEach(() => { vi.restoreAllMocks(); vi.useRealTimers(); });

it('分类分页与快捷按钮共用原底栏，翻页仍由分类浏览处理',async()=>{
  appStoreData().adminResourceStatus=false;
  appStoreData().currentConfigApp.categoryBrowseEnabled=true;
  const w=mountView();
  try{
    await flushPromises();
    const footer=w.get('.paging');
    expect(footer.get('.paging-main .paging-summary').text()).toContain('8 个展示组');
    expect(footer.find('.bottom-btns').exists()).toBe(true);
    expect(w.getComponent({name:'CategoryBrowse'}).props('externalFooter')).toBe(true);
    const pagination=footer.getComponent(ElPagination);
    expect(pagination.props('background')).toBe(true);
    pagination.vm.$emit('update:current-page',2);
    await flushPromises();
    expect(pagination.props('currentPage')).toBe(2);
    w.getComponent({name:'CategoryBrowse'}).vm.$emit('clearSelection');
    expect(w.emitted('selectResources')?.at(-1)).toEqual([undefined,true]);
    expect(mocks.list).not.toHaveBeenCalled();
  }finally{w.unmount();}
});

it('分类底栏资源按钮返回普通列表，保留配置并可切回分类浏览', async () => {
  appStoreData().adminResourceStatus = false;
  appStoreData().currentConfigApp.categoryBrowseEnabled = true;
  const w = mountView();
  try {
    await flushPromises();
    const back = w.get('.bottom-btns [aria-label="返回资源浏览"]');
    expect(back.text()).toBe('资源');
    await back.trigger('click');
    await flushPromises();
    expect(w.find('.category-view').exists()).toBe(false);
    expect(w.findComponent(ContentList).exists()).toBe(true);
    expect(w.find('[aria-label="返回资源浏览"]').exists()).toBe(false);
    expect(appStoreData().currentConfigApp.categoryBrowseEnabled).toBe(true);
    expect(mocks.list).toHaveBeenCalledOnce();
    const requests = mocks.list.mock.calls.length;
    await w.get('.bottom-btns [aria-label="分类浏览"]').trigger('click');
    await flushPromises();
    expect(w.find('.category-view').exists()).toBe(true);
    expect(w.find('.bottom-btns [aria-label="返回资源浏览"]').exists()).toBe(true);
    expect(mocks.list).toHaveBeenCalledTimes(requests);
  } finally {
    w.unmount();
  }
});

describe('管理操作后的列表刷新', () => {
  it('分页开关保存独立设置，不重新请求资源列表，管理模式暂停开关', async () => {
    appStoreData().adminResourceStatus = false;
    const wrapper = mountView();
    try {
      await flushPromises();
      const calls = mocks.list.mock.calls.length;
      await wrapper.find('.group-display button').trigger('click');
      await flushPromises();
      expect(mocks.setDisplay).toHaveBeenCalledWith('library', false);
      expect(appStoreData().currentConfigApp.mergeResourceGroups).toBe(false);
      expect(mocks.list).toHaveBeenCalledTimes(calls);
      appStoreData().adminResourceStatus = true;
      await flushPromises();
      expect(wrapper.find('.group-display button').attributes('disabled')).toBeDefined();
      expect(appStoreData().currentConfigApp.mergeResourceGroups).toBe(false);
    } finally { wrapper.unmount(); }
  });

  it('保存失败保留原开关状态，切库后旧请求不回写新库', async () => {
    appStoreData().adminResourceStatus = false;
    const wrapper = mountView();
    try {
      await flushPromises();
      mocks.setDisplay.mockResolvedValueOnce({status:false,msg:'failed'});
      await wrapper.find('.group-display button').trigger('click');
      await flushPromises();
      expect(appStoreData().currentConfigApp.mergeResourceGroups).toBe(true);
      let finish!: (value: { status: boolean; data: boolean }) => void;
      mocks.setDisplay.mockImplementationOnce(() => new Promise(resolve => { finish = resolve; }));
      await wrapper.find('.group-display button').trigger('click');
      appStoreData().currentFilesBases.id = 'other';
      finish({status:true,data:true});
      await flushPromises();
      expect(appStoreData().currentConfigApp.mergeResourceGroups).toBe(true);
    } finally { wrapper.unmount(); }
  });

  it('批量操作后重新统计文件大小，不复用操作前缓存', async () => {
    const wrapper = mountView();
    try {
      await flushPromises();
      wrapper.findComponent(ElPopover).vm.$emit('before-enter');
      await flushPromises();
      expect(mocks.stats).toHaveBeenCalledTimes(1);
      wrapper.findComponent(ContentListAdmin).vm.$emit('updateData');
      await flushPromises();
      wrapper.findComponent(ElPopover).vm.$emit('before-enter');
      await flushPromises();
      expect(mocks.stats).toHaveBeenCalledTimes(2);
    } finally { wrapper.unmount(); }
  });

  it('翻页请求未返回时立即移除上一页资源，失败后也不保留旧页', async () => {
    const wrapper = mountView();
    try {
      await flushPromises();
      let finish!: (value: ReturnType<typeof response>) => void;
      mocks.list.mockImplementationOnce(() => new Promise(resolve => { finish = resolve; }));
      await wrapper.findComponent(ElPagination).findAll('.el-pager li').find(item => item.text() === '2')!.trigger('click');
      expect(wrapper.vm.showDataList()).toEqual([]);
      finish({ ...response([], 0), status: false });
      await flushPromises();
      expect(wrapper.vm.showDataList()).toEqual([]);
    } finally { wrapper.unmount(); }
  });

  it('多次刷新乱序返回时只显示最新请求的资源', async () => {
    const wrapper = mountView();
    try {
      await flushPromises();
      let oldResult!: (value: ReturnType<typeof response>) => void;
      let newResult!: (value: ReturnType<typeof response>) => void;
      mocks.list.mockImplementationOnce(() => new Promise(resolve => { oldResult = resolve; }));
      mocks.list.mockImplementationOnce(() => new Promise(resolve => { newResult = resolve; }));
      const oldCallback = vi.fn();
      void wrapper.vm.init_DataList(oldCallback);
      void wrapper.vm.init_DataList();
      newResult(response(['latest'], 3));
      await flushPromises();
      oldResult(response(['stale'], 3));
      await flushPromises();
      expect(wrapper.vm.showDataList()).toEqual([{ id: 'latest' }]);
      expect(oldCallback).not.toHaveBeenCalled();
    } finally { wrapper.unmount(); }
  });

  it('删除末页最后一个资源后自动回到有效页并加载资源', async () => {
    const wrapper = mountView();
    try {
      await flushPromises();
      mocks.list.mockResolvedValueOnce(response(['c'], 0));
      const pagination = wrapper.findComponent(ElPagination);
      await pagination.findAll('.el-pager li').find(item => item.text() === '2')!.trigger('click');
      await flushPromises();
      mocks.list.mockImplementation(async (_library, _count, page) => page === 2 ? response([], 2) : response(['a', 'b'], 2));
      wrapper.findComponent(ContentListAdmin).vm.$emit('updateData');
      await flushPromises();
      expect(pagination.props('currentPage')).toBe(1);
      expect(wrapper.vm.showDataList().map((item: { id: string }) => item.id)).toEqual(['a', 'b']);
    } finally { wrapper.unmount(); }
  });
});

it('资源与组摘要一起发布，摘要请求未结束前不显示临时拼封',async()=>{
 appStoreData().adminResourceStatus=false;
 const item={id:'a',associationGroupId:'g',dramaSeries:[]};
 mocks.list.mockResolvedValue({status:true,data:{dataList:[item],total:1}});
 let finish!: (value:unknown)=>void;
 mocks.summaries.mockImplementationOnce(()=>new Promise(resolve=>{finish=resolve;}));
 const wrapper=mountView();
 try{
  await flushPromises();expect(wrapper.vm.showDataList()).toEqual([]);
  finish({status:true,data:{dataList:[{id:'g',count:7,preview:[item]}],total:1}});await flushPromises();
  expect(wrapper.vm.showDataList()).toEqual([item]);
  expect(wrapper.findComponent(ContentList).props('groupPage')?.summaries[0].count).toBe(7);
  expect(mocks.summaries).toHaveBeenCalledTimes(1);
 }finally{wrapper.unmount();}
});
it('2.5秒时长补采只更新时长，保留列表、资源、分集和组摘要对象，不重新请求组数据',async()=>{
 vi.useFakeTimers();appStoreData().adminResourceStatus=false;appStoreData().currentConfigApp.showVideoDuration=true;
 const item={id:'a',associationGroupId:'g',dramaSeries:[{id:'video',durationSeconds:0}]};
 mocks.list.mockResolvedValueOnce({status:true,data:{dataList:[item],total:1}});
 mocks.list.mockResolvedValue({status:true,data:{dataList:[{...item,dramaSeries:[{id:'video',durationSeconds:80}]}],total:1}});
 const wrapper=mountView();
 try{
  await flushPromises();const list=wrapper.vm.showDataList(),resource=list[0],series=resource.dramaSeries[0];
  const page=wrapper.findComponent(ContentList).props('groupPage');
  await vi.advanceTimersByTimeAsync(2500);await flushPromises();
  expect(wrapper.vm.showDataList()).toBe(list);expect(list[0]).toBe(resource);expect(resource.dramaSeries[0]).toBe(series);
  expect(series.durationSeconds).toBe(80);expect(wrapper.findComponent(ContentList).props('groupPage')).toBe(page);
  expect(mocks.summaries).toHaveBeenCalledTimes(1);
 }finally{wrapper.unmount();}
});
it('组摘要失败不阻断资源显示，等待摘要时旧页请求也不能覆盖新页',async()=>{
 appStoreData().adminResourceStatus=false;
 const item={id:'a',associationGroupId:'g'};
 mocks.list.mockResolvedValue({status:true,data:{dataList:[item],total:1}});
 let finish!: (value:unknown)=>void;
 mocks.summaries.mockImplementationOnce(()=>new Promise(resolve=>{finish=resolve;}));
 const wrapper=mountView();
 try{
  await flushPromises();mocks.list.mockResolvedValue(response(['latest'],1));void wrapper.vm.init_DataList();await flushPromises();
  expect(wrapper.vm.showDataList()).toEqual([{id:'latest'}]);
  finish({status:true,data:{dataList:[{id:'g',count:7}],total:1}});await flushPromises();
  expect(wrapper.vm.showDataList()).toEqual([{id:'latest'}]);
  mocks.list.mockResolvedValue({status:true,data:{dataList:[item],total:1}});mocks.summaries.mockRejectedValueOnce(new Error('offline'));
  void wrapper.vm.init_DataList();await flushPromises();expect(wrapper.vm.showDataList()).toEqual([item]);
  expect(wrapper.getComponent(ContentList).props('groupPage')).toBeUndefined();
  mocks.summaries.mockResolvedValueOnce({status:false,statusCode:403,transportError:false});
  void wrapper.vm.init_DataList();await flushPromises();
  expect(wrapper.getComponent(ContentList).props('groupPage')?.summaries).toEqual([]);
 }finally{wrapper.unmount();}
});

it('后台时长补采网络失败保留当前资源和时长，不产生未处理的异步异常',async()=>{
 vi.useFakeTimers();appStoreData().adminResourceStatus=false;appStoreData().currentConfigApp.showVideoDuration=true;
 const item={id:'a',dramaSeries:[{id:'video',durationSeconds:80}]};
 mocks.list.mockResolvedValueOnce({status:true,data:{dataList:[item],total:1}});
 mocks.list.mockRejectedValue(new Error('offline'));
 const wrapper=mountView();
 try{
  await flushPromises();const list=wrapper.vm.showDataList();
  await vi.advanceTimersByTimeAsync(2500);await flushPromises();
  expect(wrapper.vm.showDataList()).toBe(list);expect(list[0].dramaSeries[0].durationSeconds).toBe(80);
 }finally{wrapper.unmount();}
});

it.each(['failed','superseded'] as const)('首次初始化 %s 后重新加载成功，分页仍可继续请求',async(kind)=>{
 let finish: ((value:ReturnType<typeof response>)=>void)|undefined;
 if(kind==='superseded') mocks.list.mockImplementationOnce(()=>new Promise(resolve=>{finish=resolve;}));
 else mocks.list.mockResolvedValueOnce({...response([],0),status:false,msg:'first request failed'});
 const wrapper=mountView();
 try{
  await flushPromises();
  mocks.list.mockImplementation(async(_library,_count,page)=>response(page===2?['c']:['a','b'],3));
  void wrapper.vm.init_DataList();await flushPromises();
  expect(wrapper.vm.showDataList().map(item=>item.id)).toEqual(['a','b']);
  await wrapper.findComponent(ElPagination).findAll('.el-pager li').find(item=>item.text()==='2')!.trigger('click');
  await flushPromises();expect(mocks.list).toHaveBeenCalledTimes(3);
  expect(wrapper.vm.showDataList().map(item=>item.id)).toEqual(['c']);
  finish?.(response(['stale'],3));await flushPromises();
  expect(wrapper.vm.showDataList().map(item=>item.id)).toEqual(['c']);
 }finally{wrapper.unmount();}
});
it('关闭时长显示后，已排队的补采不再发送额外资源请求',async()=>{
 vi.useFakeTimers();appStoreData().adminResourceStatus=false;appStoreData().currentConfigApp.showVideoDuration=true;
 const wrapper=mountView();
 try{
  await flushPromises();expect(mocks.list).toHaveBeenCalledTimes(1);
  appStoreData().currentConfigApp.showVideoDuration=false;
  await vi.advanceTimersByTimeAsync(2500);await flushPromises();
  expect(mocks.list).toHaveBeenCalledTimes(1);
 }finally{wrapper.unmount();}
});

it('显示面板保存与底栏分组切换互锁，避免旧配置相互覆盖',async()=>{
 appStoreData().adminResourceStatus=false;
 let finish!:(value:unknown)=>void;
 mocks.setDisplay.mockReturnValueOnce(new Promise(resolve=>{finish=resolve;}));
 const w=mountView();
 try{
  await flushPromises();const panel=w.findComponent(CoverAdjuster);
  panel.vm.$emit('saving',true);await flushPromises();
  expect(w.get('.group-display button').attributes('disabled')).toBeDefined();
  panel.vm.$emit('saving',false);await flushPromises();
  await w.get('.group-display button').trigger('click');await flushPromises();
  expect(panel.props('disabled')).toBe(true);
  finish({status:true});await flushPromises();
  expect(panel.props('disabled')).toBe(false);
 }finally{w.unmount();}
});
it('切库可立即切换新库分组，旧库失败不提示且不解除新库等待',async()=>{
 appStoreData().adminResourceStatus=false;
 let first!:(value:unknown)=>void,second!:(value:unknown)=>void;
 mocks.setDisplay.mockImplementationOnce(()=>new Promise(resolve=>{first=resolve;})).mockImplementationOnce(()=>new Promise(resolve=>{second=resolve;}));
 const error=vi.spyOn(ElMessage,'error');const w=mountView();
 try{
  await flushPromises();await w.get('.group-display button').trigger('click');
  appStoreData().currentFilesBases.id='B';await flushPromises();
  expect(w.get('.group-display button').attributes('disabled')).toBeUndefined();
  await w.get('.group-display button').trigger('click');
  first({status:false,msg:'old failure'});await flushPromises();
  expect(error).not.toHaveBeenCalled();
  expect(w.get('.group-display button').attributes('disabled')).toBeDefined();
  second({status:true});await flushPromises();
  expect(appStoreData().currentConfigApp.mergeResourceGroups).toBe(false);
  expect(w.get('.group-display button').attributes('disabled')).toBeUndefined();
 }finally{w.unmount();}
});
