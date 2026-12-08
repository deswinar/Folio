async page => {
 const checks=[];
 const check=(name,pass)=>{checks.push({name,pass});if(!pass)throw Error(name)};
 const errors=[];page.on('pageerror',e=>errors.push(e.message));
 await page.locator('#library .tree-main').filter({hasText:'Welcome.md'}).click();
 await page.waitForFunction(()=>document.title.startsWith('Welcome.md')&&document.querySelectorAll('#toc button').length===5);
 check('Markdown reading and outline',await page.locator('#toc button').count()===5);
 await page.locator('#article a').filter({hasText:'Roadmap'}).click();
 await page.waitForFunction(()=>document.title.startsWith('Roadmap.md'));
 await page.locator('#back').click();
 await page.waitForFunction(()=>document.title.startsWith('Welcome.md'));
 check('Relative links and navigation',await page.locator('#tabs [role=tab]').count()>=2);
 await page.locator('#sourceMode').click();
 check('Source view',await page.locator('#source').isVisible());
 await page.locator('#readMode').click();
 await page.locator('#find').click();await page.locator('#findInput').fill('Folio');
 check('Find in document',await page.locator('mark.find-hit').count()>0);
 await page.locator('#findClose').click();
 await page.locator('#searchTrigger').click();await page.locator('#searchInput').fill('日本語');
 await page.waitForFunction(()=>document.querySelectorAll('#searchResults .result').length===1);
 await page.locator('#searchInput').press('Enter');
 await page.waitForFunction(()=>document.title.startsWith('日本語'));
 check('Unicode search and open',(await page.locator('#article').textContent()).includes('Catatan Unicode'));
 await page.locator('#newFile').click();await page.locator('#nameInput').fill('QA notes '+Date.now());await page.locator('#nameSubmit').click();
 await page.locator('#markdownEditor').waitFor({state:'visible'});
 await page.locator('#markdownEditor').fill('# Saved notes\n\nA local draft.');
 check('Live preview',await page.locator('#saveFile').isEnabled());
 await page.locator('#saveFile').click();await page.waitForFunction(()=>!saving&&!dirty());
 check('Explicit save',await page.evaluate(()=>!dirty()&&doc.text.includes('Saved notes')));
 await page.locator('#markdownEditor').fill('# Keep this draft');
 page.once('dialog',d=>d.dismiss());await page.locator('#readMode').click();
 check('Unsaved changes are kept on cancel',await page.locator('#markdownEditor').inputValue()==='# Keep this draft');
 // Simulate another editor saving the same document through the revision-checked API.
 await page.evaluate(async()=>{await api('save',{path:current,text:'# External update',revision:doc.revision},true)});
 await page.locator('#saveFile').click();await page.waitForFunction(()=>!saving);
 check('Conflict keeps the unsaved draft',await page.evaluate(()=>dirty()&&editor.value==='# Keep this draft'));
 check('Conflict message',(await page.locator('#toast').textContent()).includes('changed on disk'));
 page.once('dialog',d=>d.accept());await page.locator('#readMode').click();
 await page.evaluate(()=>openDoc(current,false,true));
 check('Reload shows external update',(await page.locator('#article').textContent()).includes('External update'));
 await page.evaluate(()=>{cfg.theme='dark';prefs()});
 await page.screenshot({path:'output/playwright/reader-dark.png'});
 await page.evaluate(()=>{cfg.theme='light';prefs()});
 await page.locator('#editMode').click();
 await page.screenshot({path:'output/playwright/editor-light.png'});
 await page.locator('#readMode').click();
 check('Windows drive root stays absolute',await page.evaluate(()=>parent('C:\\notes.md')==='C:\\'&&parent('/notes.md')==='/'));
 check('HTML/script content is removed',await page.evaluate(()=>{const n=document.createElement('div');n.append(safeMarkup('<script>alert(1)</script>\n\n[bad](javascript:alert(1))'));return !n.querySelector('script')&&!n.querySelector('[href^="javascript:"]')}));
 for(const size of [{width:1440,height:900},{width:1024,height:768},{width:800,height:600}]) {
  await page.setViewportSize(size);
  const bounds=await page.evaluate(()=>({body:document.body.scrollWidth,view:innerWidth,header:document.querySelector('.topbar').scrollWidth}));
  check('Layout fits '+size.width,bounds.body<=bounds.view&&bounds.header<=bounds.view);
 }
 check('No browser runtime errors',errors.length===0);
 await page.evaluate(result=>window.__folioQA=result,{checks,errors});return {checks,errors};
}
