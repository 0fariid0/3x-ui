import {useEffect} from 'react';
export function useLeaveWarning(dirty:boolean,fa:boolean){
  useEffect(()=>{
    if(!dirty)return;
    const unload=(e:BeforeUnloadEvent)=>{e.preventDefault();e.returnValue=true;};
    const leave=(e:MouseEvent)=>{
      if(e.defaultPrevented||e.metaKey||e.ctrlKey||e.shiftKey||e.altKey||e.button!==0)return;
      const link=e.target instanceof Element?e.target.closest<HTMLAnchorElement>('a[href]'):null;
      if(!link||link.target||link.download||link.pathname===location.pathname)return;
      if(!window.confirm(fa?'تغییرات ذخیره نشده‌اند. از صفحه خارج می‌شوید؟':'Discard unsaved changes?')){
        e.preventDefault();e.stopPropagation();
      }
    };
    window.addEventListener('beforeunload',unload);
    document.addEventListener('click',leave,true);
    return ()=>{window.removeEventListener('beforeunload',unload);document.removeEventListener('click',leave,true);};
  },[dirty,fa]);
}
